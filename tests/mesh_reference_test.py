"""Run with: python tests/mesh_reference_test.py /path/to/luau"""
from pathlib import Path
import subprocess
import sys
import tempfile

root = Path(__file__).resolve().parents[1]
app = root / "plugin/src/App"
change = (app / "AssetIdFilter/ChangeIds.luau").read_text()
change = change.replace('local ApiDump = require("../ApiDump")', 'local ApiDump = {isCached=function() return true end, getProperties=function() return {} end}')
change = change.replace('local retry = require("../Retry")', 'local retry = function(_, f, id) return true, f(id) end')
change = change.replace('local WaitGroup = require("../WaitGroup")', 'local WaitGroup = testWaitGroup')
wait = (app / "WaitGroup.luau").read_text()
source = """
local task = {spawn = function(f) f() end}
local function make(class)
    local obj = {ClassName=class}
    function obj:IsA(name) return self.ClassName == name or (self.ClassName == "Weld" and name == "JointInstance") end
    function obj:GetAttributes() return {} end
    function obj:GetTags() return {} end
    function obj:GetChildren() return {} end
    function obj:Destroy() self.destroyed = true end
    return obj
end
local first, second = make("MeshPart"), make("MeshPart")
local weld, value = make("Weld"), make("ObjectValue")
weld.Part0, weld.Part1, value.Value = first, second, first
local scans = 0
local assets = {}
function assets:CreateMeshPartAsync() return make("MeshPart") end
local game = {}
function game:GetService(name) if name == "AssetService" then return assets end return {} end
function game:GetDescendants() scans += 1; return {first, second, weld, value} end
local Content = {fromAssetId = function(id) return id end}
function warn(...) error("unexpected warning") end
local testWaitGroup = (function()
""" + wait + """
end)()
local replace = (function()
""" + change + """
end)()
replace({[1]={first},[2]={second}}, {{oldId=1,newId=11},{oldId=2,newId=22}})
assert(scans == 1, "expected one descendant scan")
assert(first.destroyed and second.destroyed)
assert(weld.Part0 ~= first and weld.Part1 ~= second and value.Value == weld.Part0)
assert(weld.Part0.ClassName == "MeshPart" and weld.Part1.ClassName == "MeshPart")
print("mesh reference indexing passed")
"""
with tempfile.TemporaryDirectory() as directory:
    path = Path(directory) / "mesh.luau"
    path.write_text(source)
    subprocess.run([sys.argv[1], str(path)], check=True)
