#!/bin/bash

# Script to generate self-signed SSL certificates for local development
# Run this script before building the Docker image if you want to use custom certificates

CERT_DIR="$(dirname "$0")"

echo "Generating self-signed SSL certificates..."

openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
    -keyout "${CERT_DIR}/server.key" \
    -out "${CERT_DIR}/server.crt" \
    -subj "/C=RU/ST=Moscow/L=Moscow/O=TransportPay/CN=localhost"

echo "Certificates generated successfully!"
echo "Certificate: ${CERT_DIR}/server.crt"
echo "Private Key: ${CERT_DIR}/server.key"
echo ""
echo "Note: You may need to trust the self-signed certificate in your browser."
