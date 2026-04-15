# GRIT-BFF – Backend for Frontend

Grit BFF is a project to assist any frontend client type to using [Grit](https://github.com/not-empty/grit/) microservice.

---

## Quickstart

### 1. Clone

```bash
git clone https://github.com/not-empty/grit-bff-go.git
```

### 2. Docker Compose

Bring up the service and Memcached:

```bash
docker-compose up -d
```

Enter the running container:

```bash
docker exec -it grit-bff-dev sh
```

Copy `.env.example` to `.env` and adjust if necessary

```bash
cp .env.example .env
```

Run GRIT-BFF with:

```bash
go run main.go
```

## Cors configuration

### 1. All origin enable

```bash
CORS_ENDPOINTS=*
```

### 2. Include all origins that is necessary

```bash
CORS_ENDPOINTS=http://localhost:5137,http://localhost:5138
```

## Authentication

If is necessary a custom validate like email and password, open `domains/auth/auth_service.go` and put your business code

## Create new domain

1. Copy example folder and rename to your domains name

```sh
cd domains
cp -R example mydomain
```

2. Configure in `bootstrap/bootstrap.go` other function to create your controller

```sh
func Get{YourDomain}ControllerInstance(cacheClient cache.CacheClient) *{YourDomain}.Controller {
	{YourDomain}Service := &{YourDomain}.Service{
		Api:   api.NewBaseApi(config.GetMSRequestState(), "{YourDomain}", "{YourDomain}"),
		Cache: cacheClient,
	}

	return {YourDomain}.NewController({YourDomain}Service)
}
```

3. Configure route file (`routes/routes.go`) in `setWebRoutes` function

## Microservice config

Add new config in `config/ms_config.go`

```sh
confs.Set("YOURDOMAIN", gritrequester.MSAuthConf{
    Token:   os.Getenv("SERVICE_YOURDOMAIN_TOKEN"),
    Secret:  os.Getenv("SERVICE_YOURDOMAIN_SECRET"),
    Context: os.Getenv("SERVICE_YOURDOMAIN_CONTEXT"),
    BaseUrl: os.Getenv("SERVICE_YOURDOMAIN_URL"),
})
```

Put all values in `.env` file

## Testing & Coverage

Run all tests with coverage:
```sh
./run_test.sh
```
See `./coverage.html` for details.

---

If you are using a REST API software like Insomnia or Postman you can import the ./ops/rest_environment.json and ./ops/rest_collection.json files.
