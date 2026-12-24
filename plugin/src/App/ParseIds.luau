--!strict
-- Accept comma, semicolon and whitespace separated positive integer IDs.
return function(input: string): ({ number }, boolean)
    local ids: { number } = {}
    local seen: { [number]: boolean } = {}
    for token in string.gmatch(input, "[^,%s;]+") do
        if not string.match(token, "^%d+$") then return {}, false end
        local id = tonumber(token)
        if not id or id < 1 or id > 9007199254740991 or id % 1 ~= 0 then return {}, false end
        if not seen[id] then seen[id] = true; table.insert(ids, id) end
    end
    return ids, #ids > 0
end
