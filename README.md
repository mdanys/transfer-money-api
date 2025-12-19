# transfer-money-api

## Environment Variables

Create a `.env` file in the root directory with the following configuration:

```env
# Application Environment
APP_ENV=local

# Server Configuration
SERVER_PORT=3000

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password_here
DB_NAME=transfer_money_db

# JWT Configuration
JWT_SECRET=your_jwt_secret_key_here
```

## Swagger

You can run ```swag init``` to have swagger documentation generated.
```http://localhost:3000/swagger```

## Run

finally you can run ```go run main.go```