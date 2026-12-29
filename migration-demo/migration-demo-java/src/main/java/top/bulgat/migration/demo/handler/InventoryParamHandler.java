package top.bulgat.migration.demo.handler;

import java.util.HashMap;
import java.util.Map;
import org.springframework.stereotype.Component;
import top.bulgat.migration.sdk.core.function.ParamHandler;

@Component
public class InventoryParamHandler implements ParamHandler {

    @Override
    public Map<String, Object> build(Object... args) {
        Map<String, Object> params = new HashMap<>();
        if (args != null) {
            if (args.length > 0 && args[0] != null) {
                params.put("skuId", args[0]);
            }
            if (args.length > 1 && args[1] != null) {
                params.put("userId", args[1]);
            }
            if (args.length > 2 && args[2] != null) {
                params.put("region", args[2]);
            }
        }
        return params;
    }
}
