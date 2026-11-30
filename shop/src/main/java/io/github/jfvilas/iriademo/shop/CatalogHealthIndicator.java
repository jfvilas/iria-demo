package io.github.jfvilas.iriademo.shop;

import org.springframework.boot.actuate.health.AbstractHealthIndicator;
import org.springframework.boot.actuate.health.Health;
import org.springframework.stereotype.Component;

/*
    Ready means the shop can show its catalogue, not only that the database answers: the readiness group includes
    this check (application.properties), so a pod that cannot read its products leaves the Service. A failure is
    DOWN (503), and its exception is logged.
*/
@Component("catalog")
public class CatalogHealthIndicator extends AbstractHealthIndicator {

    private final ProductRepository products;

    public CatalogHealthIndicator(ProductRepository products) {
        super("Catalog health check failed");
        this.products = products;
    }

    @Override
    protected void doHealthCheck(Health.Builder builder) {
        builder.up().withDetail("products", products.findAll().size());
    }
}
