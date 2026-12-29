package top.bulgat.migration.demo.controller;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import top.bulgat.migration.demo.model.InventoryResponse;
import top.bulgat.migration.demo.service.InventoryMigrationFacade;

@RestController
@RequestMapping("/api/v1/inventory")
public class InventoryController {

    private final InventoryMigrationFacade facade;

    public InventoryController(InventoryMigrationFacade facade) {
        this.facade = facade;
    }

    @GetMapping("/check")
    public InventoryResponse check(
            @RequestParam(name = "sku_id", defaultValue = "1001") long skuId,
            @RequestParam(name = "user_id", defaultValue = "u_vip_1") String userId,
            @RequestParam(name = "region", defaultValue = "cn") String region) {
        return facade.checkInventory(skuId, userId, region);
    }
}
