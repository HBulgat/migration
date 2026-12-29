package top.bulgat.migration.demo.service;

import java.util.ArrayList;
import org.springframework.stereotype.Service;
import top.bulgat.migration.demo.model.InventoryResponse;
import top.bulgat.migration.demo.model.InventoryResponse.Meta;
import top.bulgat.migration.demo.model.InventoryResponse.WarehouseStock;
import top.bulgat.migration.demo.repository.SeedInventoryRepository;

@Service("inventoryLegacyService")
public class InventoryLegacyService {

    private final SeedInventoryRepository repository;

    public InventoryLegacyService(SeedInventoryRepository repository) {
        this.repository = repository;
    }

    public InventoryResponse checkInventory(long skuId, String userId, String region) {
        var seed = repository.findBySkuId(skuId);
        int total = seed.warehouses().stream().mapToInt(WarehouseStock::available).sum();
        return new InventoryResponse(
                seed.skuId(),
                seed.title(),
                userId,
                region,
                total,
                seed.unitCost(),
                new Meta("legacy-inv-" + System.nanoTime(), System.currentTimeMillis(), "legacy-erp"),
                new ArrayList<>(seed.warehouses())
        );
    }
}
