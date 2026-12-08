import { UpcomingBookingsPage } from "./UpcomingBookingsPage";
import { OwnerPage } from "./OwnerPage";
import { BookingPage } from "./BookingPage";
import { Card, CardContent, CardDescription, CardHeader } from "@/components/ui/card";

const linkClassName =
  "inline-flex min-h-11 items-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/85 focus-visible:outline-2 focus-visible:outline-offset-4";

export default function App({ pathname }: { pathname: string }) {
  if (pathname === "/owner/bookings" || pathname === "/owner/bookings/")
    return <UpcomingBookingsPage />;
  if (pathname === "/owner" || pathname === "/owner/") return <OwnerPage />;
  if (pathname === "/booking" || pathname === "/booking/") return <BookingPage />;

  return (
    <main className="flex min-h-svh items-center justify-center bg-muted/40 p-6">
      <Card className="w-full max-w-lg">
        <CardHeader>
          <h1 className="text-3xl font-semibold tracking-tight">Запись на звонок</h1>
          <CardDescription className="text-base">
            Сервис помогает выбрать удобное время для звонка с владельцем календаря.
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-wrap items-center gap-4">
          <a className={linkClassName} href="/booking">
            Записаться на звонок
          </a>
          <a className="text-sm underline underline-offset-4" href="/owner">
            Панель владельца
          </a>
        </CardContent>
      </Card>
    </main>
  );
}
