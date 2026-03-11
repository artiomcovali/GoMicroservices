# Cloud Microservices Project in Go

I built this a while ago and never had the chance to upload it to GitHub.

A microservices backend for a mock rideshare platform (like Uber) I built with Go, PostgreSQL, Redis, Docker, and Kubernetes. I used Github Actions for the CI/CD pipelines.

I built this to work on my Go and RestAPI skills and to learn how to use Docker and Kubernetes.

### Ports:

8081: Auth-service

8082: Ride-service

8083: Notification-service

## How it works

First build the docker container container: `docker-compose up --build -d`

### Register a rider

```bash
curl -X POST http://localhost:8081/api/auth/register -H "Content-Type: application/json" -d '{"email":"rider@test.com","password":"pass123","name":"John","role":"rider"}'
```

### Register a driver

```bash
curl -X POST http://localhost:8081/api/auth/register -H "Content-Type: application/json" -d '{"email":"driver@test.com","password":"pass123","name":"Jane","role":"driver"}'
```

### Request a ride (use rider's token)

```bash
curl -X POST http://localhost:8082/api/rides -H "Content-Type: application/json" -H "Authorization: Bearer <RIDER_TOKEN>" -d '{"pickup_lat":40.7128,"pickup_lng":-74.006,"dropoff_lat":40.758,"dropoff_lng":-73.9855}'
```

### Driver accepts the ride

```bash
curl -X POST http://localhost:8082/api/rides/1/accept -H "Authorization: Bearer <DRIVER_TOKEN>"
```

### Start the ride

```bash
curl -X PATCH http://localhost:8082/api/rides/1/status -H "Content-Type: application/json" -H "Authorization: Bearer <DRIVER_TOKEN>" -d '{"status":"in_progress"}'
```

### Complete the ride

```bash
curl -X PATCH http://localhost:8082/api/rides/1/status -H "Content-Type: application/json" -H "Authorization: Bearer <DRIVER_TOKEN>" -d '{"status":"completed"}'
```

The completed ride will include a calculated fare based on the distance between pickup and dropoff.
