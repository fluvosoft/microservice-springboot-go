package com.microservice.kafka;

import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class ProductEvent {
    private String eventType;
    private Integer productId;
    private String productName;
    private Double productPrice;
}
