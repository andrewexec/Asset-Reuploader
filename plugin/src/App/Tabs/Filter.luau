--!strict
local UiLibrary = require("../../UiLibrary")

local parseIds = require("../ParseIds")
local HttpService = game:GetService("HttpService")
local MarketplaceService = game:GetService("MarketplaceService")

return function(ui: UiLibrary.Ui, plugin: Plugin)
	local tab = ui:CreateTab("Filter")
        local placeList

    _G.getPlaceList = function(): { number } -- guys im so sorry im just so drained :sob: will be back at full on v2.0.0, forgive me for _G use... I wont forgive myself
        local placesListValues = placeList:Get()
        local list = table.create(#placesListValues)
        for _, value in placesListValues do
            table.insert(list, tonumber(value))
        end
        return list :: { number }
    end
	
	local split1 = tab:CreateSplit()
    local strToggle = split1:CreateToggle("Search string values", function(state)
        plugin:SetSetting("StrVals", state)
    end, plugin:GetSetting("StrVals"))
    local scriptToggle = split1:CreateToggle("Search scripts", function(state)
        plugin:SetSetting("Scripts", state)
    end, plugin:GetSetting("Scripts"))
    
    local split2 = tab:CreateSplit()
    local numToggle = split2:CreateToggle("Search int/number values", function(state)
        plugin:SetSetting("NumVals", state)
    end, plugin:GetSetting("NumVals"))

    placeList = tab:CreateList()

    local pending: { [number]: boolean } = {}
    local function addPlaces(input: string)
        local ids, valid = parseIds(input)
        if not valid then ui:Notify("Notification", "Enter valid place IDs."); return end
        task.spawn(function()
            for _, placeId in ids do
                local key = tostring(placeId)
                if placeList.elements[key] or pending[placeId] then continue end
                pending[placeId] = true
                local success, info = pcall(MarketplaceService.GetProductInfo, MarketplaceService, placeId)
                pending[placeId] = nil
                if not success or info.AssetTypeId ~= 9 then
                    ui:Notify("Notification", "Invalid or unavailable place ID: " .. key)
                    continue
                end
                if placeList.elements[key] then continue end
                local element = placeList:CreateElement(key):AddDestroyButton()
                element.instance.TextLabel.Text = `({placeId}) {info.Name}`
            end
        end)
    end
 local placeInput = placeList:AddInput("Place IDs, comma separated", addPlaces)
	placeInput:AddTip(ui:CreateTip(
		"Reuploading needs a place id. Public games under the creator are found automatically."
	))


    local function readPresets(): { [string]: any }
        local raw = plugin:GetSetting("FilterPresets")
        if type(raw) ~= "string" then return {} end
        local ok, data = pcall(HttpService.JSONDecode, HttpService, raw)
        return if ok and type(data) == "table" then data else {}
    end
    local function savePresets(data: { [string]: any })
        plugin:SetSetting("FilterPresets", HttpService:JSONEncode(data))
    end
    local name = ""
    tab:CreateSplit():CreateInput("Preset name", function(input)
        if #input <= 40 and string.match(input, "^[%w _-]+$") then
            name = input
            ui:Notify("Notification", "Preset selected: " .. name)
        else
            ui:Notify("Notification", "Use a name of up to 40 letters, digits, spaces, hyphens or underscores.")
        end
    end)
    tab:CreateButton("Save filter preset", function()
        if name == "" then ui:Notify("Notification", "Enter a preset name first."); return end
        local presets = readPresets()
        presets[name] = { StrVals = strToggle.state, Scripts = scriptToggle.state, NumVals = numToggle.state, places = placeList:Get() }
        savePresets(presets)
        ui:Notify("Notification", "Saved " .. name)
    end)
    tab:CreateButton("Load filter preset", function()
        local preset = readPresets()[name]
        if type(preset) ~= "table" then ui:Notify("Notification", "Preset not found."); return end
        for _, entry in {{strToggle, preset.StrVals}, {scriptToggle, preset.Scripts}, {numToggle, preset.NumVals}} do
            if entry[1].state ~= (entry[2] == true) then entry[1]:Toggle() end
        end
        for key in placeList.elements do placeList:RemoveElement(key) end
        if type(preset.places) == "table" then addPlaces(table.concat(preset.places, ",")) end
        ui:Notify("Notification", "Loaded " .. name)
    end)
    tab:CreateButton("Delete filter preset", function()
        local presets = readPresets()
        presets[name] = nil
        savePresets(presets)
        ui:Notify("Notification", "Deleted preset if present.")
    end)
    tab:CreateButton("List filter presets", function()
        local names = {}
        for key in readPresets() do table.insert(names, key) end
        table.sort(names)
        ui:Notify("Notification", if #names > 0 then table.concat(names, ", ") else "No saved presets.")
    end)
end
