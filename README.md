# QR Link Service

Simple Go service that generates QR code images from URL paths.

## Usage

1. Run the service:
```bash
go run main.go
```

2. Access QR codes via URL:
```
http://localhost:8080/any-text-here
http://localhost:8080/https://example.com
http://localhost:8080/contact-info
```

## Docker

```bash
docker build -t qr-service .
docker run -p 8080:8080 qr-service
```

## Email Integration

QR images can be embedded in emails using:
```html
<img src="http://qrlink.com/your-id" alt="QR Code">
```
