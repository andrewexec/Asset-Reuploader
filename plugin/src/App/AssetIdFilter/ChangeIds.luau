--!strict
local ApiDump = require("../ApiDump")
local retry = require("../Retry")
local WaitGroup = require("../WaitGroup")

local ScriptEditorService = game:GetService("ScriptEditorService")
local AssetService = game:GetService("AssetService")

local cachedClassProperties: { [string]: { string } } = {}

export type IdPair = {
    newId: number,
    oldId: number
}

-- Whole numeric id token (same idea as setScriptIds). Plain gsub(oldId) can match a
-- digit prefix inside a larger rbxassetid and corrupt the URL.
local function replaceFullNumberToken(s: string, oldId: number, newId: number): string
	return string.gsub(s, `%f[%d]{oldId}%f[%D]`, tostring(newId))
end

-- Replace all mapped tokens in one pass so a newly inserted ID is never
-- mistaken for another original ID in the same source or value.
local function replaceNumberTokens(source: string, idsToChange: { IdPair }): string
    local replacements: { [string]: string } = {}
    for _, idPair in idsToChange do
        replacements[tostring(idPair.oldId)] = tostring(idPair.newId)
    end
    return (string.gsub(source, "%d+", function(token)
        return replacements[token] or token
    end))
end

local function setScriptIds(scriptInstance: LuaSourceContainer, idsToChange: { IdPair })
    -- The callback receives the current editor buffer, including edits made
    -- since discovery or while the upload was in progress.
    ScriptEditorService:UpdateSourceAsync(scriptInstance, function(source)
        return replaceNumberTokens(source, idsToChange)
    end)
end

local function setAnimationId(animation: Animation, oldId: number, newId: number)
    animation.AnimationId = replaceFullNumberToken(animation.AnimationId, oldId, newId)
end

local function setSoundId(sound: Sound, oldId: number, newId: number)
    sound.SoundId = replaceFullNumberToken(sound.SoundId, oldId, newId)
end

local function setNumberValueId(numValue: NumberValue | IntValue, oldId: number, newId: number)
    if numValue.Value == oldId then numValue.Value = newId end
end

local function setStringValueIds(strValue: StringValue, idsToChange: { IdPair })
    strValue.Value = replaceNumberTokens(strValue.Value, idsToChange)
end

local function setCharacterMesh(characterMesh: CharacterMesh, oldId: number, newId: number)
    if characterMesh.MeshId == oldId then characterMesh.MeshId = newId end
end

local function transferAttributes(oldInstance: Instance, newInstance: Instance)
    for name, value in oldInstance:GetAttributes() do
        newInstance:SetAttribute(name, value)
    end
end

local function transferTags(oldInstance: Instance, newInstance: Instance)
    for _, tag in oldInstance:GetTags() do
        newInstance:AddTag(tag)
    end
end

local function transferChildren(oldInstance: Instance, newInstance: Instance)
    for _, child in oldInstance:GetChildren() do
        if child:IsA("TouchTransmitter") then continue end
        child.Parent = newInstance
    end
end

local function transferProperties(oldInstance: Instance, newInstance: Instance)
    local className = oldInstance.ClassName
    if className ~= newInstance.ClassName then error(`oldInstance({className}) class is not equal to newInstance({newInstance.ClassName})`) end
    assert(ApiDump.isCached(), "no api dump cached")

    local cachedProperties = cachedClassProperties[className]
    if not cachedProperties then
        cachedProperties = ApiDump.getProperties(className)
        cachedClassProperties[className] = cachedProperties
    end

    for _, property in cachedProperties do
        if property == "Parent" or property == "Sandboxed" or property == "brickColor" then continue end
        (newInstance :: any)[property] = (oldInstance :: any)[property]
    end
end

type MeshReference = { instance: Instance, property: string }

local function indexMeshReferences(filteredIds: { [number]: { Instance } }, pairs: { IdPair }): { [Instance]: { MeshReference } }
    local index: { [Instance]: { MeshReference } } = {}
    for _, pair in pairs do
        for _, instance in filteredIds[pair.oldId] or {} do
            if instance:IsA("MeshPart") then index[instance] = {} end
        end
    end
    if next(index) == nil then return index end
    for _, instance in game:GetDescendants() do
        local properties = if instance:IsA("JointInstance") or instance:IsA("WeldConstraint") or instance:IsA("NoCollisionConstraint")
            then {"Part0", "Part1"} elseif instance:IsA("ObjectValue") then {"Value"} else {}
        for _, property in properties do
            local target = (instance :: any)[property]
            local refs = if target then index[target] else nil
            if refs then table.insert(refs, {instance = instance, property = property}) end
        end
    end
    return index
end

local function setMeshPart(meshPart: MeshPart, oldId: number, newId: number, references: { MeshReference })
    local contentRetrieved, content: Content = retry(3, Content.fromAssetId, newId)
    if not contentRetrieved then
        warn(`failed to get content from {newId}, skipping {oldId}`)
        return
    end

    local newMeshPart = AssetService:CreateMeshPartAsync(content, {
        CollisionFidelity = meshPart.CollisionFidelity,
        RenderFidelity = meshPart.RenderFidelity,
        FluidFidelity = meshPart.FluidFidelity
    } :: any)

    local movedChildren: { Instance } = {}
    local changedReferences: { { instance: Instance, property: string } } = {}
    local success, result = pcall(function()
        transferProperties(meshPart, newMeshPart)
        transferAttributes(meshPart, newMeshPart)
        transferTags(meshPart, newMeshPart)
        newMeshPart.Parent = meshPart.Parent
        for _, entry in references do
            if (entry.instance :: any)[entry.property] == meshPart then
                (entry.instance :: any)[entry.property] = newMeshPart
                table.insert(changedReferences, entry)
            end
        end
        for _, child in meshPart:GetChildren() do
            if child:IsA("TouchTransmitter") then continue end
            child.Parent = newMeshPart
            table.insert(movedChildren, child)
        end
    end)
    if not success then
        -- Restore moved objects before destroying the replacement.
        local restored = true
        for _, child in movedChildren do
            if not pcall(function() child.Parent = meshPart end) then restored = false end
        end
        for _, entry in changedReferences do
            if not pcall(function() (entry.instance :: any)[entry.property] = meshPart end) then restored = false end
        end
        if restored then newMeshPart:Destroy() else warn("Could not fully restore mesh; keeping replacement for recovery") end
        error(result)
    end

    meshPart:Destroy()
end

local function setSpecialMesh(specialMesh: SpecialMesh, oldId: number, newId: number)
    specialMesh.MeshId = replaceFullNumberToken(specialMesh.MeshId, oldId, newId)
end

local instanceIdSetters = {
    Animation = setAnimationId,
    Sound = setSoundId,

    NumberValue = setNumberValueId,
    IntValue = setNumberValueId,

    CharacterMesh = setCharacterMesh,
    MeshPart = setMeshPart,
    SpecialMesh = setSpecialMesh,
}

return function(filteredIds: { [number]: { Instance } }, idsToChange: { IdPair })
    local meshReferences = indexMeshReferences(filteredIds, idsToChange)
    local waitGroup = WaitGroup.new()
    local scheduled = 0
    local deadline = os.clock() + 0.006
    local function yieldIfNeeded()
        if scheduled >= 32 or os.clock() >= deadline then
            waitGroup:Wait()
            task.wait()
            scheduled = 0
            deadline = os.clock() + 0.006
        end
    end
    local textIdChanges: { [Instance]: { IdPair } } = {}

    for _, idPair in idsToChange do
        local oldId = idPair.oldId
        local newId = idPair.newId

        local instanceArray = filteredIds[oldId]
        if not instanceArray then continue end

        for _, instance in instanceArray do
            yieldIfNeeded()
            if instance:IsA("LuaSourceContainer") or instance:IsA("StringValue") then
                if not textIdChanges[instance] then textIdChanges[instance] = {} end
                table.insert(textIdChanges[instance], idPair)
                continue
            end

            local className = instance.ClassName
            local setInstanceId = instanceIdSetters[className]
            if not setInstanceId then error(`{className} is not supported`) end

            scheduled += 1
            waitGroup:Add(function()
                local success, result
                if className == "MeshPart" then
                    success, result = pcall(setMeshPart, instance :: MeshPart, oldId, newId, meshReferences[instance] or {})
                else
                    success, result = pcall(setInstanceId :: any, instance, oldId, newId)
                end
                if not success then warn("Failed to change", instance, `{oldId} to {newId}:`, result) end
            end)
        end
    end

    for instance, idPairs in textIdChanges do
        yieldIfNeeded()
        scheduled += 1
        waitGroup:Add(function()
            local success, result = pcall(function()
                if instance:IsA("LuaSourceContainer") then
                    setScriptIds(instance, idPairs)
                elseif instance:IsA("StringValue") then
                    setStringValueIds(instance, idPairs)
                end
            end)
            if not success then warn("Failed to bulk change", instance, result) end
        end)
    end

    waitGroup:Wait()
end
