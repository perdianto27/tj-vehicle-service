-- DROP TABLE public.vehicle_locations;

CREATE TABLE public.vehicle_locations (
	vehicle_id text NOT NULL,
	latitude numeric NOT NULL,
	longitude numeric NOT NULL,
	"timestamp" int8 NOT NULL
);