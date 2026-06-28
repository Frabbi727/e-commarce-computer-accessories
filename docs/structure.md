# Go Backend Architecture

Project: Computer & Accessories E-Commerce + ERP

Version: 1.0

Goal:
Build a production-grade modular backend using Go.

Principles:

* Modular Monolith
* Domain Driven Design
* Clean Architecture
* Event Driven
* API First
* Testable
* AI Friendly

---

# STACK

Language:
Go

HTTP:
Gin

Database:
PostgreSQL

Query Layer:
sqlc

Cache:
Redis

Queue:
Asynq

Storage:
S3

Migration:
golang-migrate

Container:
Docker

Auth:
JWT

Monitoring:
Prometheus

Logging:
Zap

---

# PROJECT STRUCTURE

backend/

cmd/

api/

worker/

internal/

modules/

shared/

pkg/

configs/

migrations/

scripts/

deployments/

tests/

docs/

---

# MODULE STRUCTURE

modules/

inventory/

domain/

application/

infrastructure/

presentation/

tests/

---

# DOMAIN

Purpose:
Business rules.

Allowed:

Entity

ValueObject

DomainEvent

Specification

Forbidden:

SQL

HTTP

Redis

---

# APPLICATION

Purpose:
Execute use cases.

Allowed:

UseCase

DTO

Command

Query

Service

Example:

CreateOrder

ReceiveStock

ProcessPayment

---

# INFRASTRUCTURE

Purpose:
External systems.

Contains:

sqlc

repository

redis

queue

storage

---

# PRESENTATION

Purpose:
Expose APIs.

Contains:

handler

request

response

route

middleware

---

# DEPENDENCY FLOW

Presentation

↓

Application

↓

Domain

↓

Infrastructure

No reverse dependency.

---

# MODULES

Auth

User

Catalog

Inventory

Procurement

Sales

Payment

Accounting

Shipping

Notification

Report

---

# INVENTORY RULES

Never:

product.stock

Always:

stock_transactions

Fields:

warehouse_id

product_id

quantity

movement_type

reference

Stock:

SUM(IN)

*

SUM(OUT)

---

# ACCOUNTING RULES

Double Entry.

Tables:

accounts

journals

journal_entries

Rule:

Debit = Credit

Never store balance.

Calculate balance.

---

# SALES FLOW

Cart

↓

Checkout

↓

Order

↓

Payment

↓

Invoice

↓

Shipping

---

# EVENTS

OrderPaid

↓

ReduceInventory

↓

CreateJournal

↓

SendNotification

Never direct module call.

---

# DATABASE

Use:

UUID

Indexes

FK

Soft Delete

Audit

---

# SQLC RULES

queries/

users.sql

products.sql

inventory.sql

Generate:

db/

query.go

models.go

Rules:

No raw SQL in services.

---

# API

/api/v1

Response:

Success

{
"success":true,
"data":{}
}

Error

{
"success":false,
"code":"",
"message":""
}

---

# QUEUE

Asynq

Jobs:

email

invoice

report

notification

---

# CACHE

Redis

Use:

product

cart

session

report

Avoid:

financial cache

---

# LOGGING

Use Zap.

Required:

request_id

user_id

duration

status

---

# SECURITY

JWT

RBAC

Rate Limit

Audit

Validation

---

# TESTING

Unit

Integration

Contract

Coverage:

80%

---

# CI/CD

fmt

↓

lint

↓

test

↓

build

↓

deploy

---

# BUILD ORDER

1

Auth

2

Catalog

3

Inventory

4

Procurement

5

Sales

6

Payment

7

Accounting

8

Shipping

9

Report

---

# DO NOT USE EARLY

Microservices

Kafka

Kubernetes

GraphQL

---

# START COMMANDS

go mod init

docker compose up

sqlc generate

make migrate

make run

---

FINAL TARGET

Single Deployable

Modular

ERP Ready

High Performance

Maintainable
