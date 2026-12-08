using TypeSpec.Http;

namespace Booking;

model CreateBookingRequest {
  @minLength(1)
  @pattern("\\S")
  eventTypeId: string;

  startsAt: offsetDateTime;

  @minLength(1)
  @pattern("\\S")
  guestName: string;

  /** Адрес гостя. Сервер удаляет пробельные символы по краям, затем проверяет формат email. */
  @pattern("\\S")
  guestEmail: string;

  comment?: string;
}

model BookingConfirmation extends Slot {
  id: string;
  eventTypeId: string;
  eventTypeTitle: string;
  timeZone: string;
}

@post
@route("/api/bookings")
op createBooking(@body body: CreateBookingRequest):
  | {
      @statusCode statusCode: 201;
      @body body: BookingConfirmation;
    }
  | InternalErrorResponse
  | InvalidJsonResponse
  | EventTypeNotFoundResponse
  | InvalidFieldResponse
  | {
      @statusCode statusCode: 422;
      @body body: {
        code: "invalid_slot";
        field: "startsAt";
        message: string;
      };
    }
  | {
      @statusCode statusCode: 409;
      @body body: {
        code: "slot_conflict";
        message: string;
      };
    };

model UpcomingBooking extends BookingConfirmation {
  guestName: string;

  @format("email")
  guestEmail: string;

  comment?: string;
}

@get
@route("/api/bookings/upcoming")
op getUpcomingBookings(): UpcomingBooking[] | InternalErrorResponse;
