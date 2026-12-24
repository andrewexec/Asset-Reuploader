--!strict
local UiLibrary = require("../../UiLibrary")

local parseIds = require("../ParseIds")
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
    split1:CreateToggle("Search string values", function(state)
        plugin:SetSetting("StrVals", state)
    end, plugin:GetSetting("StrVals"))
    split1:CreateToggle("Search scripts", function(state)
        plugin:SetSetting("Scripts", state)
    end, plugin:GetSetting("Scripts"))
    
    local split2 = tab:CreateSplit()
    split2:CreateToggle("Search int/number values", function(state)
        plugin:SetSetting("NumVals", state)
    end, plugin:GetSetting("NumVals"))

    placeList = tab:CreateList()

    local pending: { [number]: boolean } = {}
    local placeInput = placeList:AddInput("Place IDs, comma separated", function(input)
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
    end)
	placeInput:AddTip(ui:CreateTip(
		"Reuploading needs a place id. Public games under the creator are found automatically."
	))

end
