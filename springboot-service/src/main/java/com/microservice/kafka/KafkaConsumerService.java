package com.microservice.kafka;

import lombok.extern.slf4j.Slf4j;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Service;

@Service
@Slf4j
public class KafkaConsumerService {

    @KafkaListener(topics = "product-events", groupId = "springboot-service-group")
    public void consumeProductEvent(ProductEvent event) {
        log.info("Received product event: {}", event);
        // Process the event
        switch (event.getEventType()) {
            case "PRODUCT_CREATED":
                handleProductCreated(event);
                break;
            case "PRODUCT_UPDATED":
                handleProductUpdated(event);
                break;
            case "PRODUCT_DELETED":
                handleProductDeleted(event);
                break;
            default:
                log.warn("Unknown event type: {}", event.getEventType());
        }
    }

    private void handleProductCreated(ProductEvent event) {
        log.info("Handling product created event: Product ID={}, Name={}", 
            event.getProductId(), event.getProductName());
        // Add your business logic here
    }

    private void handleProductUpdated(ProductEvent event) {
        log.info("Handling product updated event: Product ID={}", event.getProductId());
        // Add your business logic here
    }

    private void handleProductDeleted(ProductEvent event) {
        log.info("Handling product deleted event: Product ID={}", event.getProductId());
        // Add your business logic here
    }
}
