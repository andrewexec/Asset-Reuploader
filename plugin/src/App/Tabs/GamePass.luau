--!strict
local parseIds = require("../ParseIds")
local reuploadIds = require("../ReuploadIds")
local UiLibrary = require("../../UiLibrary")

return function(ui: UiLibrary.Ui, plugin: Plugin)
    local tab = ui:CreateTab("GamePass")
    tab:CreateLabel("New passes are off sale; existing purchases do not transfer.")
    tab:CreateLabel("Selected IDs are replaced in scripts and values.")
    local list
    tab:CreateButton("Recreate and replace", function()
        local ids = {}
        for _, value in list:Get() do table.insert(ids, tonumber(value) :: number) end
        if #ids == 0 then
            ui:Notify("Notification", "Add at least one game pass ID.")
            return
        end
        reuploadIds(plugin, ui, {
            WhitelistedInstances = { "StringValue", "IntValue", "NumberValue", "LuaSourceContainer" },
            Instances = game:GetDescendants(),
        }, "GamePass", nil, ids)
    end)
    list = tab:CreateList()
    list:AddInput("Game pass IDs, comma separated", function(input)
        local ids, valid = parseIds(input)
        if not valid then ui:Notify("Notification", "Enter valid game pass IDs."); return end
        for _, id in ids do
            local key = tostring(id)
            if not list.elements[key] then list:CreateElement(key):AddDestroyButton() end
        end
    end)
end
