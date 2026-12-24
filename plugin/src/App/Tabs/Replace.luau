--!strict
local AssetIdFilter = require("../AssetIdFilter")
local getFilterOptions = require("../GetFilterOptions")
local UiLibrary = require("../../UiLibrary")
local ApiDump = require("../ApiDump")

local HttpService = game:GetService("HttpService")
local StudioService = game:GetService("StudioService")

return function(ui: UiLibrary.Ui, plugin: Plugin)
    local tab = ui:CreateTab("Replace")

    local replaceButton = tab:CreateButton("Replace ids", function()
        local file: File? = StudioService:PromptImportFile({"json"} :: any) :: File
        if not file then return end

        local fileContents = file:GetBinaryContents()

        local success, idsToReplace = pcall(HttpService.JSONDecode, HttpService, fileContents)
        if not success then
            ui:Notify("Notification", "Can't parse JSON")
            return
        end

        if type(idsToReplace) ~= "table" then
            ui:Notify("Notification", "Expected an array of ID pairs.")
            return
        end
        local validated = {}
        local seen: { [number]: number } = {}
        local count = 0
        local function validId(id: any): boolean
            return type(id) == "number" and id > 0 and id <= 9007199254740991 and id % 1 == 0
        end
        for i, idInfo in idsToReplace :: any do
            if type(i) ~= "number" or i % 1 ~= 0 or i < 1 or i > #idsToReplace or type(idInfo) ~= "table"
                or not validId(idInfo.oldId) or not validId(idInfo.newId) then
                ui:Notify("Notification", "Invalid ID pair.")
                return
            end
            count += 1
            local oldId, newId = idInfo.oldId, idInfo.newId
            if seen[oldId] and seen[oldId] ~= newId then
                ui:Notify("Notification", "Conflicting replacements for " .. oldId)
                return
            end
            if not seen[oldId] then
                seen[oldId] = newId
                table.insert(validated, {oldId = oldId, newId = newId})
            end
        end
        if count ~= #idsToReplace then
            ui:Notify("Notification", "Expected a contiguous array of ID pairs.")
            return
        end

        local filterOptions = getFilterOptions(plugin, game:GetDescendants())
        local instancesArray = filterOptions.WhitelistedInstances

        local isApiDumpCached = ApiDump.get() ~= nil
        if not isApiDumpCached then
            ui:Notify("Notification", "Could not load the API dump. Mesh replacements will be skipped.")
        end

        local classNames = isApiDumpCached and {"Animation", "Sound", "MeshPart", "CharacterMesh", "SpecialMesh"} or {"Animation", "Sound"}
        for _, className in classNames do
            table.insert(instancesArray, className)
        end
        
        local filteredIds = AssetIdFilter.filterInstances(filterOptions)
        AssetIdFilter.replaceIds(filteredIds, validated)

        warn("Finished replacing Ids")
    end)
    replaceButton.instance.LayoutOrder = 2
end
