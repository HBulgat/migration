package top.bulgat.migration.demo.model;

import java.util.List;

public record InventoryResponse(
        long skuId,
        String skuTitle,
        String userId,
        String region,
        int totalAvailable,
        double unitCost,
        Meta meta,
        List<WarehouseStock> warehouses
) {
    public record Meta(String requestId, long serverTime, String source) {}

    public record WarehouseStock(String warehouseCode, int available, int reserved) {}
}
