## Simple type of vault kyber extension

A simple proxy server compatible with vault api,
that will proxy non kyber types `[kyber512, kyber768, kyber1024]` to vault server

### Build

```shell
go build main.go
```

### Run

Start vault and enable transit

```shell
docker compose up -d
```

Run app

```shell
go run main.go
```

or

```shell
./main
``` 

### Test

```shell
go test ./...
```

with coverage

```shell
go test -cover ./...
```

with race
```shell
go test -race -count=100 ./...
```

### Requests

#### Create key

```shell
curl -X POST http://127.0.0.1:8080/v1/transit/keys/<name-of-key> \
  -H "Content-Type: application/json" \
  -H "X-Vault-Token: root" \
  --data '{
    "type": "<type-of-kyber [kyber512, kyber768, kyber1024]>"
  }'
```

#### Encrypt data

```shell
curl -X POST http://127.0.0.1:8080/v1/transit/encrypt/<name-of-key> \
  -H "Content-Type: application/json" \
  -H "X-Vault-Token: root" \
  --data '{
    "plaintext": "<base64-encoded-text>"
  }'
```

#### Decrypt data

```shell
curl -X POST http://127.0.0.1:8080/v1/transit/decrypt/<name-of-key> \
  -H "Content-Type: application/json" \
  -H "X-Vault-Token: root" \
  --data '{
    "ciphertext": "vault:v1:<encrypted-data>"
  }'
```