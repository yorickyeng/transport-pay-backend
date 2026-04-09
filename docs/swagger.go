package docs

import "github.com/swaggo/swag"

const (
	SwaggerInfoBasePath    = "/api/v1"
	SwaggerInfoHost        = "localhost:8888"
	SwaggerInfoSchemes     = "https"
	SwaggerInfoTitle       = "Transport Pay API"
	SwaggerInfoDescription = "REST API server for transport card payment authorization"
	SwaggerInfoVersion     = "1.0"
)

// SwaggerInfo holds exported Swagger Info so clients can modify it
var SwaggerInfo = swag.Spec{
	Version:     SwaggerInfoVersion,
	Host:        SwaggerInfoHost,
	BasePath:    SwaggerInfoBasePath,
	Schemes:     []string{"https"},
	Title:       SwaggerInfoTitle,
	Description: SwaggerInfoDescription,
}

// ReadDoc returns the Swagger document as a JSON string
func ReadDoc() string {
	return `{
    "swagger": "2.0",
    "info": {
        "description": "REST API server for transport card payment authorization",
        "title": "Transport Pay API",
        "version": "1.0"
    },
    "host": "localhost:8888",
    "basePath": "/api/v1",
    "schemes": ["https"],
    "securityDefinitions": {
        "BearerAuth": {
            "type": "apiKey",
            "name": "Authorization",
            "in": "header"
        }
    },
    "paths": {
        "/login": {
            "post": {
                "summary": "User login",
                "description": "Authenticate user and return JWT token",
                "tags": ["auth"],
                "consumes": ["application/json"],
                "produces": ["application/json"],
                "parameters": [
                    {
                        "description": "Login credentials",
                        "name": "request",
                        "in": "body",
                        "required": true,
                        "schema": {
                            "type": "object",
                            "properties": {
                                "login": {"type": "string"},
                                "password": {"type": "string"}
                            }
                        }
                    }
                ],
                "responses": {
                    "200": {
                        "description": "OK",
                        "schema": {
                            "type": "object",
                            "properties": {
                                "token": {"type": "string"},
                                "user": {"type": "object"}
                            }
                        }
                    },
                    "400": {"description": "Bad Request"},
                    "401": {"description": "Unauthorized"}
                }
            }
        },
        "/auth-transaction": {
            "post": {
                "summary": "Authorize transaction",
                "description": "Authorize a payment transaction from terminal",
                "tags": ["terminal"],
                "consumes": ["application/json"],
                "produces": ["application/json"],
                "parameters": [
                    {
                        "description": "Transaction authorization data",
                        "name": "request",
                        "in": "body",
                        "required": true,
                        "schema": {
                            "type": "object",
                            "properties": {
                                "card_number": {"type": "string"},
                                "amount": {"type": "number"},
                                "terminal_id": {"type": "integer"}
                            }
                        }
                    }
                ],
                "responses": {
                    "200": {"description": "Transaction authorized"},
                    "400": {"description": "Bad Request"},
                    "403": {"description": "Forbidden - Transaction declined"}
                }
            }
        },
        "/fetch-keys": {
            "get": {
                "summary": "Fetch all keys",
                "description": "Get all keys for terminal decryption",
                "tags": ["terminal"],
                "produces": ["application/json"],
                "responses": {
                    "200": {"description": "OK"},
                    "500": {"description": "Internal Server Error"}
                }
            }
        }
    }
}`
}

func init() {
	swag.Register(SwaggerInfo.Title, &SwaggerInfo)
}
