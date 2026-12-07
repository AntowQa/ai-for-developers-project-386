// Generated from the OpenAPI contract. Run mise run generate to update.
import { wrapAsPathBasedClient } from "openapi-fetch";
import { api } from "@/lib/api";

const client = wrapAsPathBasedClient(api);

export const createBooking = client["/api/bookings"].POST;
export const getUpcomingBookings = client["/api/bookings/upcoming"].GET;
export const createEventType = client["/api/event-types"].POST;
export const getEventTypes = client["/api/event-types"].GET;
export const getSlots = client["/api/event-types/{id}/slots"].GET;
export const checkHealth = client["/api/health"].GET;
