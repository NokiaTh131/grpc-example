# GRPC Example

Showcase of grpc in golang for full techstack example

techstack

- grpc
- sqlite
- gorm

## architecture

- user-service
- order-service

### user-service

Simple user service with its own database

```txt
  id PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL,
```

### order-service

Simple order service with its own database

```txt
  id PRIMARY KEY,
  user_id INT NOT NULL,
  item_name VARCHAR(255) NOT NULL,
  total_price FLOAT NOT NULL,
  quantity INT NOT NULL,
```

### APIs-gateway

Client of internal services. Provide Auth, Rate Limit, Request Aggregation and Protocol Translation (not implemented). Consider to use ready to use proxy like Envoy, Kong, Nginx.

### (optional) gRPC-gateway

gRPC-Gateway is a plugin of protoc. It reads a gRPC service definition and generates a reverse-proxy server which translates a RESTful JSON. allow each service to provide APIs in both gRPC and RESTful style at the same time.

## Run 

Go to each service directory and run

```sh
$ go run cmd/main.go
```

## Diagram
<img width="2206" height="2148" alt="gRPC-example" src="https://github.com/user-attachments/assets/89ae6fe9-93e6-49f9-8f9b-37d770b213f4" />

