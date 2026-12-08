import "@typespec/http";
import "./calendar.tsp";
import "./bookings.tsp";

using TypeSpec.Http;

@service(#{ title: "Booking API" })
namespace Booking;

model Owner {
  displayName: string;
  timeZone: string;
}

model CreateEventType {
  @minLength(1)
  @maxLength(64)
  @pattern("^[A-Za-z0-9_-]{1,64}$")
  id: string;

  @minLength(1)
  @pattern("\\S")
  title: string;

  description?: string;

  @minValue(1)
  @maxValue(540)
  durationMinutes: int32;
}

model EventType is CreateEventType;

model InternalErrorResponse {
  @statusCode statusCode: 500;
  @body body: {
    code: "internal_error";
    message: string;
  };
}

model InvalidJsonResponse {
  @statusCode statusCode: 400;
  @body body: {
    code: "invalid_json";
    message: string;
  };
}

model InvalidFieldResponse {
  @statusCode statusCode: 422;
  @body body: {
    code: "invalid_field";
    field?: string;
    message: string;
  };
}

@post
@route("/api/event-types")
op createEventType(@body body: CreateEventType):
  | {
      @statusCode statusCode: 201;
      @body body: EventType;
    }
  | InvalidJsonResponse
  | InvalidFieldResponse
  | {
      @statusCode statusCode: 409;
      @body body: {
        code: "event_type_id_conflict";
        field: "id";
        message: "Этот ID типа встречи уже занят";
      };
    }
  | InternalErrorResponse;

model Catalog {
  owner: Owner;
  eventTypes: EventType[];
}

@get
@route("/api/event-types")
op getEventTypes(): Catalog | InternalErrorResponse;

model Health {
  status: "ok";
}

model DatabaseUnavailable {
  code: 14;
  message: "database unavailable";
  details: unknown[];
}

@get
@route("/api/health")
op checkHealth():
  | Health
  | {
      @statusCode statusCode: 503;
      @body body: DatabaseUnavailable;
    };
