// Package docs holds the Swagger 2.0 specification for the Irteya API.
package docs

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "Irteya API",
    "description": "REST API for users, products, and orders.",
    "version": "1.0"
  },
  "host": "localhost:8080",
  "basePath": "/",
  "paths": {
    "/users": {
      "post": {
        "summary": "Register a new user (create user)",
        "description": "Creates a user. Age must be at least 18 and password at least 8 characters.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          {
            "in": "body",
            "name": "body",
            "required": true,
            "schema": { "$ref": "#/definitions/RegisterUserRequest" }
          }
        ],
        "responses": {
          "201": { "description": "Created", "schema": { "$ref": "#/definitions/UserResponse" } },
          "400": { "description": "Bad request (e.g. too young or short password)", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/users/{id}": {
      "get": {
        "summary": "Get user by ID",
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "string", "format": "uuid" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/UserResponse" } },
          "400": { "description": "Invalid ID", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "User not found", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/users/{user_id}/orders": {
      "post": {
        "summary": "Place an order",
        "description": "Creates an order for the user with one or more items. Each product must be in stock.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "user_id", "required": true, "type": "string", "format": "uuid" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateOrderRequest" } }
        ],
        "responses": {
          "201": { "description": "Created", "schema": { "$ref": "#/definitions/OrderResponse" } },
          "400": { "description": "Bad request", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Product not found", "schema": { "$ref": "#/definitions/Error" } },
          "409": { "description": "Product out of stock", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      },
      "get": {
        "summary": "List orders for user",
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "user_id", "required": true, "type": "string", "format": "uuid" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "type": "array", "items": { "$ref": "#/definitions/OrderResponse" } } },
          "400": { "description": "Invalid user ID", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/products": {
      "post": {
        "summary": "Create a product",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/CreateProductRequest" } }
        ],
        "responses": {
          "201": { "description": "Created", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "Bad request", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      },
      "get": {
        "summary": "List all products",
        "produces": ["application/json"],
        "responses": {
          "200": { "description": "OK", "schema": { "type": "array", "items": { "$ref": "#/definitions/ProductResponse" } } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/products/{id}": {
      "get": {
        "summary": "Get product by ID",
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "string", "format": "uuid" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "Invalid ID", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Product not found", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      },
      "patch": {
        "summary": "Update product (partial)",
        "description": "Updates a product by ID. Only provided fields are updated; omitted fields are left unchanged.",
        "consumes": ["application/json"],
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "string", "format": "uuid" },
          { "in": "body", "name": "body", "required": true, "schema": { "$ref": "#/definitions/UpdateProductRequest" } }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/ProductResponse" } },
          "400": { "description": "Invalid ID or request body", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Product not found", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    },
    "/orders/{id}": {
      "get": {
        "summary": "Get order by ID",
        "produces": ["application/json"],
        "parameters": [
          { "in": "path", "name": "id", "required": true, "type": "string", "format": "uuid" }
        ],
        "responses": {
          "200": { "description": "OK", "schema": { "$ref": "#/definitions/OrderResponse" } },
          "400": { "description": "Invalid ID", "schema": { "$ref": "#/definitions/Error" } },
          "404": { "description": "Order not found", "schema": { "$ref": "#/definitions/Error" } },
          "500": { "description": "Internal server error", "schema": { "$ref": "#/definitions/Error" } }
        }
      }
    }
  },
  "definitions": {
    "Error": {
      "type": "object",
      "properties": { "error": { "type": "string" } }
    },
    "RegisterUserRequest": {
      "type": "object",
      "required": ["firstname", "lastname", "age", "password"],
      "properties": {
        "firstname": { "type": "string" },
        "lastname": { "type": "string" },
        "age": { "type": "integer" },
        "is_married": { "type": "boolean" },
        "password": { "type": "string" }
      }
    },
    "UserResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "firstname": { "type": "string" },
        "lastname": { "type": "string" },
        "fullname": { "type": "string" },
        "age": { "type": "integer" },
        "is_married": { "type": "boolean" }
      }
    },
    "CreateProductRequest": {
      "type": "object",
      "properties": {
        "description": { "type": "string" },
        "tags": { "type": "array", "items": { "type": "string" } },
        "quantity": { "type": "integer" },
        "price": { "type": "integer", "format": "int64" }
      }
    },
    "UpdateProductRequest": {
      "type": "object",
      "description": "All fields optional; only provided fields are updated.",
      "properties": {
        "description": { "type": "string" },
        "tags": { "type": "array", "items": { "type": "string" } },
        "quantity": { "type": "integer" },
        "price": { "type": "integer", "format": "int64" }
      }
    },
    "ProductResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "description": { "type": "string" },
        "tags": { "type": "array", "items": { "type": "string" } },
        "quantity": { "type": "integer" },
        "price": { "type": "integer", "format": "int64" }
      }
    },
    "OrderItemRequest": {
      "type": "object",
      "required": ["product_id", "quantity"],
      "properties": {
        "product_id": { "type": "string", "format": "uuid" },
        "quantity": { "type": "integer" }
      }
    },
    "CreateOrderRequest": {
      "type": "object",
      "required": ["items"],
      "properties": {
        "items": {
          "type": "array",
          "minItems": 1,
          "items": { "$ref": "#/definitions/OrderItemRequest" }
        }
      }
    },
    "OrderItemResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "product_id": { "type": "string", "format": "uuid" },
        "quantity": { "type": "integer" },
        "unit_price": { "type": "integer", "format": "int64" },
        "product_description": { "type": "string" },
        "product_tags_snapshot": { "type": "array", "items": { "type": "string" } }
      }
    },
    "OrderResponse": {
      "type": "object",
      "properties": {
        "id": { "type": "string", "format": "uuid" },
        "user_id": { "type": "string", "format": "uuid" },
        "created_at": { "type": "string" },
        "items": { "type": "array", "items": { "$ref": "#/definitions/OrderItemResponse" } }
      }
    }
  }
}`

// SwaggerInfo holds exported Swagger Info.
var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8080",
	BasePath:         "/",
	Title:            "Irteya API",
	Description:      "REST API for users, products, and orders.",
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
}

func init() {
	swag.Register(SwaggerInfo.InfoInstanceName, SwaggerInfo)
}
