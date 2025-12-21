USER_SVC_DIR=user-service
ORDER_SVC_DIR=order-service

# Generate gRPC code for both services
proto:
	@echo "Generating gRPC code for user-service..."
	cd $(USER_SVC_DIR) && protoc --go_out=. --go-grpc_out=. proto/user.proto

	@echo "Generating gRPC code for order-service..."
	cd $(ORDER_SVC_DIR) && protoc --go_out=. --go-grpc_out=. proto/order.proto
	cd $(ORDER_SVC_DIR) && protoc --go_out=. --go-grpc_out=. proto/user.proto

# Start both gRPC servers simultaneously
start:
	@echo "Starting both gRPC services..."
	(cd $(USER_SVC_DIR) && go run cmd/main.go) & \
	(cd $(ORDER_SVC_DIR) && go run cmd/main.go) & \
	wait

.PHONY: proto start
