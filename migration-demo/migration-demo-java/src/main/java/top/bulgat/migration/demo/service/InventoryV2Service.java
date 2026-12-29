package top.bulgat.migration.demo.service;

import java.util.ArrayList;
import java.util.Collections;
import org.springframework.stereotype.Service;
import top.bulgat.migration.demo.model.InventoryResponse;
import top.bulgat.migration.demo.model.InventoryResponse.Meta;
import top.bulgat.migration.demo.model.InventoryResponse.WarehouseStock;
import top.bulgat.migration.demo.repository.SeedInventoryRepository;

@Service("inventoryV2Service")
public class InventoryV2Service {

    private final SeedInventoryRepository repository;

    public InventoryV2Service(SeedInventoryRepository repository) {
        this.repository = repository;
    }

    public InventoryResponse checkInventory(long skuId, String userId, String region) {
        if (userId != null && userId.contains("err")) {
            throw new IllegalStateException("inventory-v2: redis cluster timeout");
        }
        var seed = repository.findBySkuId(skuId);
        var reversed = new ArrayList<>(seed.warehouses());
        Collections.reverse(reversed); // 模拟新服务返回分仓顺序不同（可由 SORT 规则消除）

        int total = reversed.stream().mapToInt(WarehouseStock::available).sum();
        if (skuId == 1004L) {
            total -= 2; // 模拟 sku_id=1004 真实库存同步差异
        }
        return new InventoryResponse(
                seed.skuId(),
                seed.title(),
                userId,
                region,
                total,
                seed.unitCost() + 0.002, // 微小浮点差异（可由 TOLERANCE 规则过滤）
                new Meta("v2-inv-" + System.nanoTime(), System.currentTimeMillis(), "inventory-service-v2"),
                reversed
        );
    }
}
