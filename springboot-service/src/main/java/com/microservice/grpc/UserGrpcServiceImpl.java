package com.microservice.grpc;

import com.microservice.entity.User;
import com.microservice.service.UserService;
import io.grpc.stub.StreamObserver;
import lombok.RequiredArgsConstructor;
import lombok.extern.slf4j.Slf4j;
import net.devh.boot.grpc.server.service.GrpcService;
import org.springframework.stereotype.Service;

@GrpcService
@Service
@RequiredArgsConstructor
@Slf4j
public class UserGrpcServiceImpl extends UserServiceGrpc.UserServiceImplBase {

    private final UserService userService;

    @Override
    public void getUser(GetUserRequest request, StreamObserver<UserResponse> responseObserver) {
        log.info("gRPC: Getting user with id: {}", request.getId());
        try {
            User user = userService.getUserById(request.getId());
            UserResponse response = UserResponse.newBuilder()
                    .setId(user.getId())
                    .setName(user.getName())
                    .setEmail(user.getEmail())
                    .setPhoneNumber(user.getPhoneNumber() != null ? user.getPhoneNumber() : "")
                    .setIsActive(user.getIsActive() != null ? user.getIsActive() : true)
                    .build();
            responseObserver.onNext(response);
            responseObserver.onCompleted();
        } catch (Exception e) {
            log.error("Error in getUser gRPC call", e);
            responseObserver.onError(e);
        }
    }

    @Override
    public void createUser(CreateUserRequest request, StreamObserver<UserResponse> responseObserver) {
        log.info("gRPC: Creating user with email: {}", request.getEmail());
        try {
            User user = new User();
            user.setName(request.getName());
            user.setEmail(request.getEmail());
            user.setPhoneNumber(request.getPhoneNumber());
            user.setIsActive(true);

            User createdUser = userService.createUser(user);
            UserResponse response = UserResponse.newBuilder()
                    .setId(createdUser.getId())
                    .setName(createdUser.getName())
                    .setEmail(createdUser.getEmail())
                    .setPhoneNumber(createdUser.getPhoneNumber() != null ? createdUser.getPhoneNumber() : "")
                    .setIsActive(createdUser.getIsActive() != null ? createdUser.getIsActive() : true)
                    .build();
            responseObserver.onNext(response);
            responseObserver.onCompleted();
        } catch (Exception e) {
            log.error("Error in createUser gRPC call", e);
            responseObserver.onError(e);
        }
    }

    @Override
    public void getAllUsers(GetAllUsersRequest request, StreamObserver<GetAllUsersResponse> responseObserver) {
        log.info("gRPC: Getting all users");
        try {
            GetAllUsersResponse.Builder responseBuilder = GetAllUsersResponse.newBuilder();
            userService.getAllUsers().forEach(user -> {
                UserResponse userResponse = UserResponse.newBuilder()
                        .setId(user.getId())
                        .setName(user.getName())
                        .setEmail(user.getEmail())
                        .setPhoneNumber(user.getPhoneNumber() != null ? user.getPhoneNumber() : "")
                        .setIsActive(user.getIsActive() != null ? user.getIsActive() : true)
                        .build();
                responseBuilder.addUsers(userResponse);
            });
            responseObserver.onNext(responseBuilder.build());
            responseObserver.onCompleted();
        } catch (Exception e) {
            log.error("Error in getAllUsers gRPC call", e);
            responseObserver.onError(e);
        }
    }
}
