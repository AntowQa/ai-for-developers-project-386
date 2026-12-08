import { useEffect, useState } from "react";
import type { components } from "@/gen/schema";
import { getUpcomingBookings } from "@/gen/sdk";
import { MeetingTime } from "./BookingForm";

type UpcomingBooking = components["schemas"]["UpcomingBooking"];

export function UpcomingBookingsPage() {
  const [bookings, setBookings] = useState<UpcomingBooking[]>();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    let timer: number | undefined;

    function showUpcoming(list: UpcomingBooking[], clockOffset: number) {
      const now = Date.now() + clockOffset;
      const upcoming = list.filter((booking) => Date.parse(booking.endsAt) > now);
      setBookings(upcoming);
      if (upcoming.length) {
        // Non-overlapping meetings are ordered by start, so the first also ends first.
        const untilEnd = Date.parse(upcoming[0].endsAt) - now;
        timer = window.setTimeout(() => showUpcoming(upcoming, clockOffset), untilEnd);
      }
    }

    async function load() {
      try {
        const { data, response } = await getUpcomingBookings({ signal: controller.signal });
        if (controller.signal.aborted) return;
        if (data) {
          const clockOffset = Date.parse(response.headers.get("Date") ?? "") - Date.now();
          // HTTP Date has whole-second precision. Keep a synchronized device clock.
          showUpcoming(data, Math.abs(clockOffset) >= 1000 ? clockOffset : 0);
        } else setFailed(true);
      } catch {
        if (!controller.signal.aborted) setFailed(true);
      }
    }
    void load();
    return () => {
      controller.abort();
      window.clearTimeout(timer);
    };
  }, []);

  return (
    <main className="mx-auto max-w-2xl space-y-8 px-6 py-10 sm:py-16">
      <header className="space-y-4">
        <a href="/owner" className="text-sm underline underline-offset-4">
          Панель владельца
        </a>
        <h1 className="text-3xl font-semibold tracking-tight">Предстоящие встречи</h1>
      </header>
      {failed && <p role="alert">Не удалось загрузить записи. Обновите страницу.</p>}
      {!bookings && !failed && <p role="status">Загружаем записи…</p>}
      {bookings?.length === 0 && <p>Пока нет предстоящих встреч.</p>}
      {bookings && bookings.length > 0 && (
        <ol className="grid gap-4">
          {bookings.map((booking) => (
            <li key={booking.id} className="space-y-3 rounded-lg border p-5">
              <h2 className="text-xl font-semibold">{booking.eventTypeTitle}</h2>
              <MeetingTime slot={booking} timeZone={booking.timeZone} />
              <dl className="grid gap-3 border-t pt-3">
                <div>
                  <dt className="text-sm text-muted-foreground">Гость</dt>
                  <dd>{booking.guestName}</dd>
                </div>
                <div>
                  <dt className="text-sm text-muted-foreground">Email</dt>
                  <dd className="break-all">{booking.guestEmail}</dd>
                </div>
                {booking.comment && (
                  <div>
                    <dt className="text-sm text-muted-foreground">Комментарий</dt>
                    <dd className="whitespace-pre-wrap break-words">{booking.comment}</dd>
                  </div>
                )}
              </dl>
            </li>
          ))}
        </ol>
      )}
    </main>
  );
}
