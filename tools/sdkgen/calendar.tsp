using TypeSpec.Http;

namespace Booking;

model Slot {
  startsAt: utcDateTime;
  endsAt: utcDateTime;
}

model Availability {
  fromDate: plainDate;
  throughDate: plainDate;
  timeZone: string;
  slots: Slot[];
}

model EventTypeNotFoundResponse {
  @statusCode statusCode: 404;
  @body body: {
    code: "event_type_not_found";
    message: string;
  };
}

model AvailabilityResponse {
  @header("Booking-Refresh-After-Ms") refreshAfterMs: int32;
  @body body: Availability;
}

@get
@route("/api/event-types/{id}/slots")
op getSlots(@path id: string):
  | AvailabilityResponse
  | EventTypeNotFoundResponse
  | InternalErrorResponse;
