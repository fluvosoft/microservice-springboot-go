# Neon DB Setup Guide

This project uses **Neon DB** (serverless PostgreSQL) with **2 separate databases** - one for each microservice.

## Architecture

```
┌─────────────────────────────────────┐
│         Neon DB (Cloud)             │
│  ┌────────────┐  ┌────────────┐    │
│  │  userdb    │  │ productdb  │    │
│  │(Spring Boot│  │  (Go       │    │
│  │ Service)   │  │  Service)  │    │
│  └────────────┘  └────────────┘    │
└─────────────────────────────────────┘
```

## Setup Steps

### 1. Create Neon Account
1. Go to https://neon.tech
2. Sign up for a free account
3. Create a new project

### 2. Create First Database (User DB)
1. In Neon dashboard, create a new database called `userdb`
2. Copy the connection string
   - Format: `postgresql://user:password@host.neon.tech/userdb?sslmode=require`
3. Save it for Spring Boot service

### 3. Create Second Database (Product DB)
1. In the same Neon project, create another database called `productdb`
2. Copy the connection string
   - Format: `postgresql://user:password@host.neon.tech/productdb?sslmode=require`
3. Save it for Go service

### 4. Configure Environment Variables

#### For Local Development

Create a `.env` file in the project root:

```env
# User Database (Spring Boot)
NEON_USER_DB_URL=postgresql://user:password@ep-xxx-xxx.us-east-2.aws.neon.tech/userdb?sslmode=require
NEON_USER_DB_USERNAME=your_username
NEON_USER_DB_PASSWORD=your_password

# Product Database (Go)
NEON_PRODUCT_DB_URL=postgresql://user:password@ep-xxx-xxx.us-east-2.aws.neon.tech/productdb?sslmode=require
```

#### For Docker

Update `docker-compose.yml` environment variables or use a `.env` file:

```yaml
environment:
  - SPRING_DATASOURCE_URL=${NEON_USER_DB_URL}
  - SPRING_DATASOURCE_USERNAME=${NEON_USER_DB_USERNAME}
  - SPRING_DATASOURCE_PASSWORD=${NEON_USER_DB_PASSWORD}
  - DB_CONNECTION_STRING=${NEON_PRODUCT_DB_URL}
```

## Benefits of Using Neon DB

✅ **No local disk usage** - Database is in the cloud  
✅ **Serverless** - Auto-scales, pay for what you use  
✅ **Free tier available** - Great for development  
✅ **Separate databases** - True microservice isolation  
✅ **Easy to share** - Team members can use same databases  
✅ **Backups included** - Automatic backups  

## Connection String Format

Neon provides connection strings in this format:
```
postgresql://[user]:[password]@[host]/[database]?sslmode=require
```

Example:
```
postgresql://myuser:mypass@ep-cool-darkness-123456.us-east-2.aws.neon.tech/userdb?sslmode=require
```

## Testing Connection

### Test Spring Boot Connection
```bash
# The service will automatically connect on startup
cd springboot-service
mvn spring-boot:run
```

### Test Go Service Connection
```bash
# Set environment variable
export DB_CONNECTION_STRING="postgresql://user:pass@host.neon.tech/productdb?sslmode=require"
cd go-service
go run .
```

## Troubleshooting

### Connection Issues
- Make sure SSL mode is `require` in connection string
- Check firewall settings (Neon allows connections from anywhere by default)
- Verify credentials are correct

### Database Not Found
- Ensure you created both databases in Neon dashboard
- Check database names match exactly (case-sensitive)

### Environment Variables Not Loading
- For Docker: Make sure `.env` file is in project root
- For local: Export variables or use `.env` file with a loader

## Security Notes

⚠️ **Never commit `.env` file to Git!**  
✅ `.env` is already in `.gitignore`  
✅ Use `.env.example` as a template  
✅ For production, use secrets management (AWS Secrets Manager, etc.)
