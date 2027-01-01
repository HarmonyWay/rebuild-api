import { test, expect, type Page } from "@playwright/test";
const user = {
  id: "test-user",
  email: "reader@example.com",
  timezone: "UTC",
  created_at: "2027-01-01",
};
async function anonymous(page: Page) {
  await page.route("**/api/v1/me", (route) =>
    route.fulfill({ status: 401, json: { error: "unauthorized" } }),
  );
}
for (const width of [320, 390, 768, 1440]) {
  for (const path of ["/login", "/register"]) {
    test(`auth layout ${width} ${path}`, async ({ page }) => {
      await anonymous(page);
      await page.setViewportSize({ width, height: 900 });
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toHaveText(
        path === "/login" ? "С возвращением." : "Создать аккаунт",
      );
      await page.evaluate(() => document.fonts.ready);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBeTruthy();
      await expect(page.locator("#email")).toHaveAttribute(
        "autocomplete",
        "email",
      );
      await expect(page.locator("#password")).toHaveAttribute(
        "type",
        "password",
      );
      await page
        .getByRole("button", { name: "Показать пароль", exact: true })
        .click();
      await expect(page.locator("#password")).toHaveAttribute("type", "text");
      await page.screenshot({
        path: `artifacts/auth-${path.slice(1)}-${width}.png`,
        fullPage: true,
      });
    });
  }
}
test("protected deep link survives switch to registration and login", async ({
  page,
}) => {
  await anonymous(page);
  await page.route("**/api/v1/auth/register", async (route) => {
    expect(route.request().postDataJSON()).toEqual({
      email: user.email,
      password: "Password123",
      timezone: expect.any(String),
    });
    await route.fulfill({ status: 201, json: user });
  });
  await page.route("**/api/v1/plans/current", (route) =>
    route.fulfill({ status: 404, json: { error: "plan_not_found" } }),
  );
  await page.goto("/plan?goal=hair#hair-recommendation");
  await expect(page).toHaveURL(/\/login\?returnTo=/);
  await page
    .getByRole("link", { name: "Зарегистрироваться", exact: true })
    .click();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "Создать аккаунт",
  );
  await page.getByLabel("Электронная почта").fill(user.email);
  await page.locator("#password").fill("Password123");
  await page.locator("#confirm").fill("Password123");
  await page
    .getByRole("button", { name: "Создать аккаунт", exact: true })
    .click();
  await expect(page).toHaveURL(/\/plan\?goal=hair#hair-recommendation$/);
  await expect(
    page.getByRole("heading", { name: "Плана пока нет" }),
  ).toBeVisible();
  await expect(page.locator(".home-recommendation")).toHaveCount(0);
});
test("confirmation mismatch never sends a registration request", async ({
  page,
}) => {
  await anonymous(page);
  let submissions = 0;
  page.on("request", (request) => {
    if (request.url().includes("/auth/register")) submissions++;
  });
  await page.goto("/register");
  await page.getByLabel("Электронная почта").fill(user.email);
  await page.locator("#password").fill("Password123");
  await page.locator("#confirm").fill("Different123");
  await page
    .getByRole("button", { name: "Создать аккаунт", exact: true })
    .click();
  await expect(page.getByRole("alert")).toHaveText("Пароли не совпадают.");
  expect(submissions).toBe(0);
});
test("failed login shows API error and retry works without external redirect", async ({
  page,
}) => {
  await anonymous(page);
  let attempt = 0;
  await page.route("**/api/v1/auth/login", (route) =>
    route.fulfill(
      ++attempt === 1
        ? { status: 401, json: { error: "invalid_credentials" } }
        : { json: user },
    ),
  );
  await page.route("**/api/v1/plans/current", (route) =>
    route.fulfill({ status: 404, json: { error: "plan_not_found" } }),
  );
  await page.goto("/login?returnTo=https://example.com");
  await page.getByLabel("Электронная почта").fill(user.email);
  await page.locator("#password").fill("Password123");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page.getByRole("alert")).toHaveText(
    "Неверный email или пароль.",
  );
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page).toHaveURL(/\/plan$/);
});
test("session bootstrap failures remain recoverable and do not masquerade as logout", async ({
  page,
}) => {
  let healthy = false;
  await page.route("**/api/v1/me", (route) =>
    route.fulfill(
      healthy
        ? { json: user }
        : { status: 503, json: { error: "internal_error" } },
    ),
  );
  await page.route("**/api/v1/plans/current", (route) =>
    route.fulfill({ status: 404, json: { error: "plan_not_found" } }),
  );
  await page.goto("/plan");
  await expect(
    page.getByRole("heading", { name: "Не удалось проверить сессию" }),
  ).toBeVisible();
  await expect(page).toHaveURL(/\/plan$/);
  healthy = true;
  await page.getByRole("button", { name: "Повторить попытку" }).click();
  await expect(
    page.getByRole("heading", { name: "Плана пока нет" }),
  ).toBeVisible();
  await page.reload();
  await expect(
    page.getByRole("heading", { name: "Плана пока нет" }),
  ).toBeVisible();
});
test("logout failure keeps account visible; successful logout clears it", async ({
  page,
}) => {
  await page.route("**/api/v1/me", (route) => route.fulfill({ json: user }));
  await page.route("**/api/v1/plans/current", (route) =>
    route.fulfill({ status: 404, json: { error: "plan_not_found" } }),
  );
  let attempts = 0;
  await page.route("**/api/v1/auth/logout", (route) =>
    route.fulfill(
      ++attempts === 1
        ? { status: 500, json: { error: "internal_error" } }
        : { status: 204 },
    ),
  );
  await page.goto("/plan");
  await page
    .locator(".app-shell__sidebar")
    .getByRole("button", { name: "Профиль", exact: true })
    .click();
  await page.getByRole("button", { name: "Выйти из аккаунта" }).click();
  await expect(page.getByRole("dialog")).toContainText(user.email);
  await expect(page.getByRole("alert")).not.toBeEmpty();
  await page.getByRole("button", { name: "Выйти из аккаунта" }).click();
  await expect(page).toHaveURL(/\/login(?:\?returnTo=.*)?$/);
});
test("real plan content is rendered without demo details", async ({ page }) => {
  await page.route("**/api/v1/me", (route) => route.fulfill({ json: user }));
  await page.route("**/api/v1/plans/current", (route) =>
    route.fulfill({
      json: {
        status: "ready",
        content: {
          summary: "Индивидуальный фокус",
          haircut: { teaser: "Моя стрижка" },
          skincare: { teaser: "Мой уход" },
          wardrobe: { teaser: "Мой гардероб" },
        },
      },
    }),
  );
  await page.goto("/plan");
  await expect(page.getByText("Индивидуальный фокус")).toBeVisible();
  await page.getByRole("link", { name: "Открыть уход", exact: true }).click();
  await expect(page.locator(".plan-detail")).toContainText("Мой уход");
  await expect(page.locator(".plan-detail ol")).toHaveCount(0);
});
