package top.bulgat.migration.demo.service;

import org.springframework.stereotype.Service;
import top.bulgat.migration.demo.handler.InventoryParamHandler;
import top.bulgat.migration.demo.model.InventoryResponse;
import top.bulgat.migration.sdk.starter.annotation.Migration;

@Service
public class InventoryMigrationFacade {

    @Migration(
            key = "inventory-check-query",
            oldMethod = "inventoryLegacyService#checkInventory",
            newMethod = "inventoryV2Service#checkInventory",
            paramHandler = InventoryParamHandler.class
    )
    public InventoryResponse checkInventory(long skuId, String userId, String region) {
        throw new UnsupportedOperationException("Intercepted by @Migration AOP");
    }
}
