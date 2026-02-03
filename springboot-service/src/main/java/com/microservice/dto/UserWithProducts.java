package com.microservice.dto;

import com.microservice.entity.User;
import lombok.AllArgsConstructor;
import lombok.Data;
import lombok.NoArgsConstructor;

import java.util.List;

@Data
@NoArgsConstructor
@AllArgsConstructor
public class UserWithProducts {
    private User user;
    private List<Product> products;
}
