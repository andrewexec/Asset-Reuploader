--!strict
local parseIds = require("../ParseIds")
local getFilterOptions = require("../GetFilterOptions")
local reuploadIds = require("../ReuploadIds")
local ApiDump = require("../ApiDump")
local UiLibrary = require("../../UiLibrary")

return function(ui: UiLibrary.Ui, plugin: Plugin)
    local tab = ui:CreateTab("AssetIds")
    tab:CreateLabel("Paste IDs separated by commas, spaces or newlines.")
    local list: any
    for _, assetType in {"Animation", "Sound", "Mesh", "GamePass"} do
        tab:CreateButton("Reupload " .. assetType, function()
            if assetType == "Mesh" and not ApiDump.get() then
                ui:Notify("Notification", "Could not load the Roblox API dump. Try again.")
                return
            end
            local ids = {}
            for _, value in list:Get() do table.insert(ids, tonumber(value) :: number) end
            if #ids == 0 then ui:Notify("Notification", "Add at least one ID."); return end
            local filter = getFilterOptions(plugin, game:GetDescendants())
            if assetType == "Animation" or assetType == "Sound" then
                table.insert(filter.WhitelistedInstances, assetType)
            elseif assetType == "Mesh" then
                for _, className in {"MeshPart", "SpecialMesh", "CharacterMesh"} do
                    table.insert(filter.WhitelistedInstances, className)
                end
            end
            reuploadIds(plugin, ui, filter, assetType :: any, _G.getPlaceList(), ids)
        end)
    end
    list = tab:CreateList()
    list:AddInput("Paste asset IDs", function(input)
        local ids, valid = parseIds(input)
        if not valid then ui:Notify("Notification", "Enter positive integer IDs separated by commas or spaces."); return end
        for _, id in ids do
            local key = tostring(id)
            if not list.elements[key] then list:CreateElement(key):AddDestroyButton() end
        end
    end)
end
