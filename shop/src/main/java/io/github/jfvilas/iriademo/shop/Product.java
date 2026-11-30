package io.github.jfvilas.iriademo.shop;

import java.math.BigDecimal;

public record Product(long id, String name, BigDecimal price, int stock, String discountCode) {
}
