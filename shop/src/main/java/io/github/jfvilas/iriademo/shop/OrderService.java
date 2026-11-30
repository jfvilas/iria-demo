package io.github.jfvilas.iriademo.shop;

import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;

import javax.sql.DataSource;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.dao.DataAccessResourceFailureException;
import org.springframework.stereotype.Service;

/*
    Placing an order: the stock is checked and taken in one transaction, so two buyers never get the last unit.
    It works on a plain JDBC connection to hold the row lock between the check and the update.
*/
@Service
public class OrderService {

    private static final Logger log = LoggerFactory.getLogger(OrderService.class);

    private final DataSource dataSource;

    public OrderService(DataSource dataSource) {
        this.dataSource = dataSource;
    }

    public long place(long productId, int quantity) {
        try {
            Connection c = dataSource.getConnection();
            c.setAutoCommit(false);
            int stock = lockStock(c, productId);
            // fail fast: when there is no stock there is nothing to write, so no transaction to finish
            if (stock < quantity) {
                throw new OutOfStockException(productId, quantity, stock);
            }
            try {
                long orderId = takeStock(c, productId, quantity);
                c.commit();
                log.info("order {} placed: product {} x{}", orderId, productId, quantity);
                return orderId;
            }
            finally {
                c.close();
            }
        }
        catch (SQLException e) {
            throw new DataAccessResourceFailureException("could not place the order for product " + productId, e);
        }
    }

    private int lockStock(Connection c, long productId) throws SQLException {
        try (PreparedStatement ps = c.prepareStatement("SELECT stock FROM product WHERE id = ? FOR UPDATE")) {
            ps.setLong(1, productId);
            try (ResultSet rs = ps.executeQuery()) {
                return rs.next() ? rs.getInt(1) : 0;
            }
        }
    }

    private long takeStock(Connection c, long productId, int quantity) throws SQLException {
        try (PreparedStatement ps = c.prepareStatement("UPDATE product SET stock = stock - ? WHERE id = ?")) {
            ps.setInt(1, quantity);
            ps.setLong(2, productId);
            ps.executeUpdate();
        }
        try (PreparedStatement ps = c.prepareStatement("INSERT INTO orders (product_id, quantity) VALUES (?, ?) RETURNING id")) {
            ps.setLong(1, productId);
            ps.setInt(2, quantity);
            try (ResultSet rs = ps.executeQuery()) {
                rs.next();
                return rs.getLong(1);
            }
        }
    }
}
