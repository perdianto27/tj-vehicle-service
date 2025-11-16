## 🚀 Getting Started

```bash
# Setup environment
cp .env-example .env

# create table
CREATE TABLE public.vehicle_locations (
	vehicle_id text NOT NULL,
	latitude numeric NOT NULL,
	longitude numeric NOT NULL,
	"timestamp" int8 NOT NULL
);

# Docker Run
docker compose up --build -d
```
<p align="center" ><img height="400px" src="https://github.com/perdianto27/tj-vehicle-service/blob/master/design.png"> </p>