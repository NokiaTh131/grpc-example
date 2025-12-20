# GRPC practice

showcase of grpc in golang for full techstack practice

techstack

- grpc
- sqlite
- gorm

## architecture

- user-service
- order-service

### user-service

simple user service with its own database

```txt
  id PRIMARY KEY,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255) NOT NULL,
```

### order-service

simple order service with its own database

```txt
  id PRIMARY KEY,
  user_id INT NOT NULL,
  item_name VARCHAR(255) NOT NULL,
  total_price FLOAT NOT NULL,
  quantity INT NOT NULL,
```

## Run 

go to each service directory and run

```sh
$ go run cmd/main.go
```

