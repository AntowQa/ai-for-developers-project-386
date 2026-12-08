import { useState } from "react";
import { CalendarDays, Clock3, Globe2, PanelsTopLeft, PhoneCall } from "lucide-react";
import { UpcomingBookingsPage } from "./UpcomingBookingsPage";
import { OwnerPage } from "./OwnerPage";
import { BookingPage } from "./BookingPage";

function HomePage() {
  const [today] = useState(() => new Date());
  const part = (options: Intl.DateTimeFormatOptions) =>
    today.toLocaleDateString("ru-RU", { ...options, timeZone: "Europe/Moscow" });

  return (
    <main className="shell home">
      <section className="hero">
        <div className="hero-copy">
          <h1>Запись на звонок</h1>
          <p>Выберите встречу и время в календаре. Для записи понадобятся только имя и email.</p>
          <a className="button hero-button" href="/booking">
            Записаться на звонок
          </a>
        </div>
        <div className="calendar-art" aria-hidden="true">
          <div className="tearoff">
            <div className="binding">
              <i />
              <i />
              <i />
              <i />
              <i />
            </div>
            <div className="tearoff-heading">
              <span>{part({ month: "long" })}</span>
              <span>{part({ year: "numeric" })}</span>
            </div>
            <strong>{part({ day: "2-digit" })}</strong>
            <div className="tearoff-weekday">{part({ weekday: "long" })}</div>
          </div>
          <div className="phone-stamp">
            <PhoneCall />
          </div>
        </div>
      </section>
      <section className="schedule" aria-labelledby="schedule-title">
        <h2 id="schedule-title">Когда можно записаться</h2>
        <dl className="schedule-facts">
          <div>
            <CalendarDays aria-hidden="true" />
            <dt>Период записи</dt>
            <dd>Ближайшие 14 дней</dd>
          </div>
          <div>
            <Clock3 aria-hidden="true" />
            <dt>Часы встреч</dt>
            <dd>Будни, 09:00–18:00</dd>
          </div>
          <div>
            <Globe2 aria-hidden="true" />
            <dt>Часовой пояс</dt>
            <dd>Московское время</dd>
          </div>
        </dl>
      </section>
    </main>
  );
}

export default function App({ pathname }: { pathname: string }) {
  const path = pathname.replace(/\/$/, "");
  const owner = path === "/owner";
  const upcoming = path === "/owner/bookings";
  const booking = path === "/booking";
  const home = !owner && !upcoming && !booking;
  return (
    <>
      <header className="site-header">
        <div className="shell header-inner">
          <div className="brand">
            <span className="brand-mark">
              <PhoneCall aria-hidden="true" size={19} />
            </span>
            Календарь звонков
          </div>
          {home || upcoming ? (
            <a className="header-link" href="/owner">
              <PanelsTopLeft size={17} aria-hidden="true" />
              Панель владельца
            </a>
          ) : (
            <a className="header-link" href="/">
              На главную
            </a>
          )}
        </div>
      </header>
      {upcoming ? (
        <UpcomingBookingsPage />
      ) : owner ? (
        <OwnerPage />
      ) : booking ? (
        <BookingPage />
      ) : (
        <HomePage />
      )}
    </>
  );
}
