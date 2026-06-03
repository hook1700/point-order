-- decr_stock.lua
-- 批量原子扣减库存
-- KEYS: shop:{shopId}:stock:{skuId1}, shop:{shopId}:stock:{skuId2}, ...
-- ARGV: quantity1, quantity2, ...
-- 返回: 1=成功, -1=某个SKU库存不足(返回不足的key索引), -2=SKU不存在

local keyCount = #KEYS

-- 第一轮：检查所有 SKU 库存是否充足
for i = 1, keyCount do
    local stock = redis.call('GET', KEYS[i])
    if stock == false then
        return {-2, i}
    end
    local current = tonumber(stock)
    local required = tonumber(ARGV[i])
    if current < required then
        return {-1, i}
    end
end

-- 第二轮：执行扣减
local results = {}
for i = 1, keyCount do
    local remaining = redis.call('DECRBY', KEYS[i], tonumber(ARGV[i]))
    table.insert(results, remaining)
end

return {1, unpack(results)}
