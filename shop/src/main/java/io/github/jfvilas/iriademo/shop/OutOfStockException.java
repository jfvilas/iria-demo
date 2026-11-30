package io.github.jfvilas.iriademo.shop;

import org.springframework.http.HttpStatus;
import org.springframework.web.bind.annotation.ResponseStatus;

@ResponseStatus(HttpStatus.CONFLICT)
public class OutOfStockException extends RuntimeException {

    public OutOfStockException(long productId, int requested, int available) {
        super("product " + productId + ": " + requested + " requested, " + available + " in stock");
    }
}
