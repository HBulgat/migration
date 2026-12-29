package top.bulgat.migration.demo.repository;

import java.util.List;
import java.util.Map;
import org.springframework.stereotype.Repository;
import top.bulgat.migration.demo.model.InventoryResponse.WarehouseStock;

/**
 * 预置商品与分仓库存种子数据。
 */
@Repository
public class SeedInventoryRepository {

    public record SkuSeed(long skuId, String title, double unitCost, List<WarehouseStock> warehouses) {}

    private final Map<Long, SkuSeed> catalog = Map.of(
            1001L, new SkuSeed(1001L, "机械键盘 Pro", 599.00, List.of(
                    new WarehouseStock("WH-SH-01", 80, 12),
                    new WarehouseStock("WH-BJ-01", 40, 5))),
            1002L, new SkuSeed(1002L, "静音鼠标 Air", 149.50, List.of(
                    new WarehouseStock("WH-SH-01", 180, 20),
                    new WarehouseStock("WH-SZ-01", 120, 8))),
            1003L, new SkuSeed(1003L, "USB-C 扩展坞", 199.00, List.of(
                    new WarehouseStock("WH-SH-01", 55, 4),
                    new WarehouseStock("WH-HZ-01", 30, 2))),
            1004L, new SkuSeed(1004L, "4K 显示器 27寸", 2499.00, List.of(
                    new WarehouseStock("WH-SH-01", 25, 3),
                    new WarehouseStock("WH-BJ-01", 15, 1)))
    );

    public SkuSeed findBySkuId(long skuId) {
        return catalog.getOrDefault(skuId, catalog.get(1001L));
    }
}
