package io.github.jfvilas.iriademo.shop;

import java.util.List;
import java.util.Map;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api")
public class ShopController {

    public record OrderRequest(long productId, int quantity) {
    }

    private final ProductRepository products;
    private final OrderService orders;

    public ShopController(ProductRepository products, OrderService orders) {
        this.products = products;
        this.orders = orders;
    }

    @GetMapping("/products")
    public List<Product> products() {
        return products.findAll();
    }

    @PostMapping("/orders")
    public Map<String, Long> order(@RequestBody OrderRequest request) {
        return Map.of("orderId", orders.place(request.productId(), Math.max(1, request.quantity())));
    }
}
