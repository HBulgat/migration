package top.bulgat.migration.demo;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import top.bulgat.migration.sdk.starter.annotation.EnableMigration;

@SpringBootApplication
@EnableMigration
public class InventoryDemoApplication {

    public static void main(String[] args) {
        SpringApplication.run(InventoryDemoApplication.class, args);
    }
}
