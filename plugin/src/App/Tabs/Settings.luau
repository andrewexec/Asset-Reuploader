--!strict
local Connection = require("../Connection")
local HttpService = game:GetService("HttpService")
local UiLibrary = require("../../UiLibrary")

return function(ui: UiLibrary.Ui, plugin: Plugin)
    local tab = ui:CreateTab("Settings")

    local split = tab:CreateSplit()
    local portInput; portInput = split:CreateInput("Port: " .. plugin:GetSetting("Port"), function(input)
        local newPort = tonumber(input)
        if not newPort then return end

        if newPort < 1024 or newPort > 49151 then
            ui:Notify("Notification", "Port has to be between 1024-49151.")
            return
        end

        plugin:SetSetting("Port", newPort)
        portInput.instance.TextBox.PlaceholderText = "Port: " .. newPort
    end)
    split:CreateToggle("Export json when done", function(state)
        plugin:SetSetting("ExportJSON", state)
    end, plugin:GetSetting("ExportJSON"))

    tab:CreateButton("Diagnose connection", function()
        local connection = Connection.new(plugin:GetSetting("Port"))
        local version = string.match(script.Parent.Parent.Parent.Parent.Version.Value, "^%s*(.-)%s*$") or ""
        local ok, response = connection:Send("/diagnostics", HttpService:JSONEncode({
            pluginVersion = version, placeId = game.PlaceId
        }))
        connection:Destroy()
        if not ok then
            ui:Notify("Connection diagnostics", "Cannot reach the companion on port " .. tostring(plugin:GetSetting("Port")) .. ". Check the port and Studio HTTP permission. " .. response)
            return
        end
        local decoded, checks = pcall(HttpService.JSONDecode, HttpService, response)
        if not decoded or type(checks) ~= "table" then
            ui:Notify("Connection diagnostics", "Invalid response. Update the companion.")
            return
        end
        local lines = {}
        for _, check in checks do
            table.insert(lines, (if check.ok then "OK " else "FAIL ") .. check.name .. ": " .. check.message)
        end
        ui:Notify("Connection diagnostics", table.concat(lines, "\n"))
    end)
end
