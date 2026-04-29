#!/bin/bash

# CA
openssl genrsa -out rootCA.key 4096
openssl req -x509 -new -key rootCA.key -out rootCA.pem -subj "/CN=RootCA"

# Intermediate
openssl genrsa -out intermediate.key 4096
openssl req -new -key intermediate.key -out intermediate.csr -subj "/CN=Intermediate"
openssl x509 -req -in intermediate.csr -CA rootCA.pem -CAkey rootCA.key -out intermediate.pem -CAcreateserial

# Client (for NodeA)
openssl genrsa -out client.key 2048
openssl req -new -key client.key -out client.csr -subj "/CN=Client"
openssl x509 -req -in client.csr -CA intermediate.pem -CAkey intermediate.key -out client.crt -CAcreateserial

# Server (for Hub)
openssl genrsa -out server.key 2048
openssl req -new -key server.key -out server.csr -subj "/CN=hub"
openssl x509 -req -in server.csr -CA intermediate.pem -CAkey intermediate.key -out server.crt -CAcreateserial

# Rename intermediate for client code consistency
cp intermediate.pem intermediateCA.pem
