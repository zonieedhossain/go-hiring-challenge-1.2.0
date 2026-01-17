# Go Hiring Challenge

This repository contains a Go application for managing products and their prices, including functionalities for CRUD operations and seeding the database with initial data.

## Project Structure

1. **cmd/**: Contains the main application and seed command entry points.

   - `server/main.go`: The main application entry point, serves the REST API.
   - `seed/main.go`: Command to seed the database with initial product data.

2. **app/**: Contains the application logic.
3. **sql/**: Contains a very simple database migration scripts setup.
4. **models/**: Contains the data models and repositories used in the application.
5. `.env`: Environment variables file for configuration.

## Setup Code Repository

1. Create a github/bitbucket/gitlab repository and push all this code as-is.
2. Create a new branch, and provide a pull-request against the main branch with your changes. Instructions to follow.

## Application Setup

- Ensure you have Go installed on your machine.
- Ensure you have Docker installed on your machine.
- Important makefile targets:
  - `make tidy`: will install all dependencies.
  - `make docker-up`: will start the required infrastructure services via docker containers.
  - `make seed`: ⚠️ Will destroy and re-create the database tables.
  - `make test`: Will run the tests.
  - `make run`: Will start the application.
  - `make docker-down`: Will stop the docker containers.

Follow up for the assignemnt here: [ASSIGNMENT.md](ASSIGNMENT.md)

---

# Implementation Summary

This document explains what has been implemented based on the given instructions.

## Catalog Endpoint

- The catalog endpoint uses a repository interface instead of a concrete database implementation.
- Products are fetched through this interface to keep the handler simple and easy to test.

## Product Categories

- A new product category model is added.
- Each category has:
    - an internal ID
    - a unique code
    - a name
- Products are linked to categories using a foreign key.
- Categories are created as:
    - Clothing → PROD001, PROD004, PROD007
    - Shoes → PROD002, PROD006
    - Accessories → PROD003, PROD005, PROD008

## Catalog Response

- The catalog response includes product category information.
- Internal database fields are not returned in the API response.


## Pagination

- The catalog endpoint supports pagination using `offset` and `limit`.
- Default values:
    - offset: 0
    - limit: 10
- Limit must be between 1 and 100.
- The response includes the total number of products.

## Filtering

- Products can be filtered by:
    - category code
    - price less than a given value
- Invalid filter values return a bad request response.

## Product Details Endpoint

- A product details endpoint is available at `/catalog/{code}`.
- It returns:
    - product information
    - category
    - variants
- If a variant does not have a price, it uses the product price.
- Errors are handled properly.
- Unit tests are included.

### Route format note

- The route is defined as `/catalog/{code}` instead of `/catalog/:code`.
- This follows the Go `net/http` ServeMux path parameter format.
- It avoids using framework-specific syntax and works with the standard library router.

## Categories Endpoint

### GET /categories
- Returns all categories.
- Unit tests are included.

### POST /categories
- Creates a new category using JSON input.
- Requires `code` and `name`.
- Duplicate category codes are handled correctly.
- Unit tests are included.

## Testing

- Unit tests are written for catalog handlers.
- Unit tests are written for category handlers.
- Repositories are mocked in handler tests.
- Tests can be run using:

## Error Handling and Logging

- Database errors are not returned directly to the client.
- Errors are mapped to proper HTTP status codes.
- Errors are logged inside handlers for debugging.

## Submission Check

- The project is zipped from the root directory.
- No environment files or secrets are included.
- All tests pass.
- The zip file contains source code, migrations, tests and README.

## Final Note

All tasks from the instructions are completed.
