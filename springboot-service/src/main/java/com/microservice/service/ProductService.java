package com.microservice.service;

import com.microservice.dto.Product;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.core.ParameterizedTypeReference;
import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.stereotype.Service;
import org.springframework.web.reactive.function.client.WebClient;
import org.springframework.web.reactive.function.client.WebClientResponseException;
import reactor.core.publisher.Mono;

import java.util.List;

@Service
public class ProductService {

    private final WebClient webClient;

    public ProductService(@Value("${go.service.url}") String goServiceUrl) {
        this.webClient = WebClient.builder()
                .baseUrl(goServiceUrl)
                .build();
    }

    public List<Product> getAllProducts() {
        try {
            return webClient.get()
                    .uri("/api/products")
                    .accept(MediaType.APPLICATION_JSON)
                    .retrieve()
                    .bodyToMono(new ParameterizedTypeReference<List<Product>>() {})
                    .block();
        } catch (WebClientResponseException e) {
            throw new RuntimeException("Failed to fetch products from Go service: " + e.getMessage(), e);
        }
    }

    public Product getProductById(Integer id) {
        try {
            return webClient.get()
                    .uri("/api/products/{id}", id)
                    .accept(MediaType.APPLICATION_JSON)
                    .retrieve()
                    .bodyToMono(Product.class)
                    .block();
        } catch (WebClientResponseException.NotFound e) {
            return null;
        } catch (WebClientResponseException e) {
            throw new RuntimeException("Failed to fetch product from Go service: " + e.getMessage(), e);
        }
    }

    public Product createProduct(Product product) {
        try {
            return webClient.post()
                    .uri("/api/products")
                    .contentType(MediaType.APPLICATION_JSON)
                    .bodyValue(product)
                    .retrieve()
                    .bodyToMono(Product.class)
                    .block();
        } catch (WebClientResponseException e) {
            throw new RuntimeException("Failed to create product in Go service: " + e.getMessage(), e);
        }
    }

    public boolean isGoServiceAvailable() {
        try {
            String response = webClient.get()
                    .uri("/health")
                    .retrieve()
                    .bodyToMono(String.class)
                    .block();
            return response != null;
        } catch (Exception e) {
            return false;
        }
    }
}
