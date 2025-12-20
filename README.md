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

Client of internal services. Provide Auth, Rate Limit, Request Aggregation and Protocol Translation

## Run 

Go to each service directory and run

```sh
$ go run cmd/main.go
```

## Diagram
<img width="3533" height="3170" alt="gRPC-example" src="https://github.com/user-attachments/assets/0d24a9a4-677b-4461-99a6-8508cc5b00f8" />

