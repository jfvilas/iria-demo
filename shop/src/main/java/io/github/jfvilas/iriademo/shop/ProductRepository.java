package io.github.jfvilas.iriademo.shop;

import java.util.List;

import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Repository;

@Repository
public class ProductRepository {

    private final JdbcTemplate jdbc;

    public ProductRepository(JdbcTemplate jdbc) {
        this.jdbc = jdbc;
    }

    public List<Product> findAll() {
        return jdbc.query(
            "SELECT p.id, p.name, p.price, p.stock, p.discount_code FROM product p ORDER BY p.id",
            (rs, n) -> new Product(rs.getLong("id"), rs.getString("name"), rs.getBigDecimal("price"), rs.getInt("stock"), rs.getString("discount_code")));
    }
}
