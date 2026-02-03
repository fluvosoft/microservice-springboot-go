package com.microservice.kafka;

import com.microservice.entity.User;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.kafka.support.SendResult;
import org.springframework.stereotype.Service;

import java.util.concurrent.CompletableFuture;

@Service
@RequiredArgsConstructor
@Slf4j
public class KafkaProducerService {

    private final KafkaTemplate<String, Object> kafkaTemplate;

    public void sendUserCreatedEvent(User user) {
        String topic = "user-events";
        UserEvent event = new UserEvent("USER_CREATED", user.getId(), user.getName(), user.getEmail());
        
        CompletableFuture<SendResult<String, Object>> future = kafkaTemplate.send(topic, event);
        future.whenComplete((result, exception) -> {
            if (exception == null) {
                log.info("Sent user created event: {} with offset=[{}]", 
                    event, result.getRecordMetadata().offset());
            } else {
                log.error("Unable to send user created event: {} due to: {}", 
                    event, exception.getMessage());
            }
        });
    }

    public void sendUserUpdatedEvent(User user) {
        String topic = "user-events";
        UserEvent event = new UserEvent("USER_UPDATED", user.getId(), user.getName(), user.getEmail());
        
        kafkaTemplate.send(topic, event).whenComplete((result, exception) -> {
            if (exception == null) {
                log.info("Sent user updated event: {}", event);
            } else {
                log.error("Unable to send user updated event: {}", exception.getMessage());
            }
        });
    }

    public void sendUserDeletedEvent(Long userId) {
        String topic = "user-events";
        UserEvent event = new UserEvent("USER_DELETED", userId, null, null);
        
        kafkaTemplate.send(topic, event).whenComplete((result, exception) -> {
            if (exception == null) {
                log.info("Sent user deleted event: {}", event);
            } else {
                log.error("Unable to send user deleted event: {}", exception.getMessage());
            }
        });
    }
}
