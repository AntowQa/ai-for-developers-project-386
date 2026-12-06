import "@typespec/http";
import "./calendar.tsp";

using TypeSpec.Http;

@service(#{ title: "Booking API" })
namespace Booking;

model Owner {
  displayName: string;
  timeZone: string;
}

model EventType {
  id: string;
  title: string;
  description?: string;

  @minValue(1)
  @maxValue(540)
  durationMinutes: int32;
}

model Catalog {
  owner: Owner;
  eventTypes: EventType[];
}

@get
@route("/api/event-types")
op getEventTypes(): Catalog;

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
