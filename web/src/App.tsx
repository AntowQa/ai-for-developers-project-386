import { Card, CardContent, CardDescription, CardHeader } from "@/components/ui/card";

const linkClassName =
  "inline-flex min-h-11 items-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-primary/85 focus-visible:outline-2 focus-visible:outline-offset-4";

export default function App({ pathname }: { pathname: string }) {
  const page =
    pathname === "/booking" || pathname === "/booking/"
      ? {
          description: "Онлайн-запись пока недоступна",
          href: "/",
          linkText: "На главную",
        }
      : {
          description: "Сервис помогает выбрать удобное время для звонка с владельцем календаря.",
          href: "/booking",
          linkText: "Записаться на звонок",
        };

  return (
    <main className="flex min-h-svh items-center justify-center bg-muted/40 p-6">
      <Card className="w-full max-w-lg">
        <CardHeader>
          <h1 className="text-3xl font-semibold tracking-tight">Запись на звонок</h1>
          <CardDescription className="text-base">{page.description}</CardDescription>
        </CardHeader>
        <CardContent>
          <a className={linkClassName} href={page.href}>
            {page.linkText}
          </a>
        </CardContent>
      </Card>
    </main>
  );
}
