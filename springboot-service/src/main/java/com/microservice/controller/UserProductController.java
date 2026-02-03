package com.microservice.controller;

import com.microservice.dto.Product;
import com.microservice.dto.UserWithProducts;
import com.microservice.entity.User;
import com.microservice.service.ProductService;
import com.microservice.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api")
@CrossOrigin(origins = "*")
public class UserProductController {

    @Autowired
    private UserService userService;

    @Autowired
    private ProductService productService;

    /**
     * Example of inter-service communication:
     * This endpoint combines data from both services
     * Spring Boot service calls Go service to get products
     */
    @GetMapping("/users/{userId}/with-products")
    public ResponseEntity<UserWithProducts> getUserWithProducts(@PathVariable Long userId) {
        // Get user from Spring Boot service (local)
        User user = userService.getUserById(userId);
        if (user == null) {
            return ResponseEntity.notFound().build();
        }

        // Get products from Go service (remote call)
        List<Product> products = productService.getAllProducts();

        UserWithProducts userWithProducts = new UserWithProducts(user, products);
        return ResponseEntity.ok(userWithProducts);
    }

    /**
     * Proxy endpoint to get all products from Go service
     * This demonstrates Spring Boot calling Go service
     */
    @GetMapping("/products")
    public ResponseEntity<List<Product>> getAllProducts() {
        try {
            List<Product> products = productService.getAllProducts();
            return ResponseEntity.ok(products);
        } catch (Exception e) {
            return ResponseEntity.status(503)
                    .header("X-Error", "Go service unavailable")
                    .build();
        }
    }

    /**
     * Proxy endpoint to get a specific product from Go service
     */
    @GetMapping("/products/{id}")
    public ResponseEntity<Product> getProductById(@PathVariable Integer id) {
        Product product = productService.getProductById(id);
        if (product != null) {
            return ResponseEntity.ok(product);
        }
        return ResponseEntity.notFound().build();
    }

    /**
     * Proxy endpoint to create a product in Go service
     */
    @PostMapping("/products")
    public ResponseEntity<Product> createProduct(@RequestBody Product product) {
        try {
            Product createdProduct = productService.createProduct(product);
            return ResponseEntity.ok(createdProduct);
        } catch (Exception e) {
            return ResponseEntity.status(503)
                    .header("X-Error", "Go service unavailable")
                    .build();
        }
    }

    /**
     * Health check that also checks Go service connectivity
     */
    @GetMapping("/health/combined")
    public ResponseEntity<String> combinedHealth() {
        boolean goServiceAvailable = productService.isGoServiceAvailable();
        String status = String.format(
            "Spring Boot Service: Running\nGo Service: %s",
            goServiceAvailable ? "Available" : "Unavailable"
        );
        return ResponseEntity.ok(status);
    }
}
