--!strict
local getFilterOptions = require("../GetFilterOptions")
local reuploadIds = require("../ReuploadIds")
local UiLibrary = require("../../UiLibrary")
local ApiDump = require("../ApiDump")

local Selection = game:GetService("Selection")

local meshSettings: { [string]: string } = {
    ["MeshParts"] = "MeshPart",
    ["SpecialMeshes"] = "SpecialMesh",
    ["CharacterMeshes"] = "CharacterMesh"
}

return function(ui: UiLibrary.Ui, plugin: Plugin)
	local tab = ui:CreateTab("Mesh")

    local function ensureApiDump(): boolean
        if ApiDump.get() then return true end
        ui:Notify("Notification", "Could not load the Roblox API dump. Try again.")
        return false
    end

    local split = tab:CreateSplit()
    split:CreateToggle("Search mesh parts", function(state)
        plugin:SetSetting("MeshParts", state)
    end, plugin:GetSetting("MeshParts"))
    split:CreateToggle("Search special meshes", function(state)
        plugin:SetSetting("SpecialMeshes", state)
    end, plugin:GetSetting("SpecialMeshes"))

    local split2 = tab:CreateSplit()
    split2:CreateToggle("Search character meshes", function(state)
        plugin:SetSetting("CharacterMeshes", state)
    end, plugin:GetSetting("CharacterMeshes"))

	tab:CreateButton("Reupload", function()
        if plugin:GetSetting("MeshParts") and not ensureApiDump() then return end
        local filter = getFilterOptions(plugin, game:GetDescendants())
        for settingName, className in meshSettings do
            if not plugin:GetSetting(settingName) then continue end
            table.insert(filter.WhitelistedInstances, className)
        end

		reuploadIds(plugin, ui, filter, "Mesh", _G.getPlaceList()) -- forgive me
	end)
	
	tab:CreateButton("Reupload Selected", function()
        if not ensureApiDump() then return end
        local filter = {
            WhitelistedInstances = {
                "MeshPart", "SpecialMesh", "CharacterMesh", 
                "StringValue", "NumberValue", "IntValue",
                "LuaSourceContainer",
            },
            Instances = Selection:Get()
        }

        reuploadIds(plugin, ui, filter, "Mesh", _G.getPlaceList()) -- forgive me
	end)
end
