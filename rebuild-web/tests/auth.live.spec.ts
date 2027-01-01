import { expect, test } from "@playwright/test";

for (const width of [1440, 390]) {
  test(`real API registration, persisted session and login ${width}`, async ({
    page,
    context,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    const email = `auth-${width}-${Date.now()}@example.com`;
    const password = "Rebuild-test-123";
    await page.goto("/register");
    await expect(page.getByRole("heading", { level: 1 })).toHaveText(
      "Создать аккаунт",
    );
    await page.getByLabel("Электронная почта").fill(email);
    await page.locator("#password").fill(password);
    await page.locator("#confirm").fill(password);
    await page
      .getByRole("button", { name: "Создать аккаунт", exact: true })
      .click();
    await expect(page).toHaveURL(/\/plan$/);
    await expect(
      page.getByRole("heading", { name: "Плана пока нет" }),
    ).toBeVisible();
    const cookie = (await context.cookies()).find(
      (c) => c.name === "rebuild_session",
    );
    expect(cookie?.httpOnly).toBe(true);
    expect(cookie?.sameSite).toBe("Lax");
    expect(
      await page.evaluate(() =>
        Object.keys(localStorage).filter((key) =>
          /token|password|session/i.test(key),
        ),
      ),
    ).toEqual([]);
    const generation = await context.request.post("/api/v1/plans/generate", {
      data: {},
    });
    expect(generation.status()).toBe(503);
    expect(await generation.json()).toEqual({
      error: "generation_unavailable",
    });
    await page.reload();
    await expect(
      page.getByRole("heading", { name: "Плана пока нет" }),
    ).toBeVisible();
    const profile =
      width < 1024
        ? page.locator(".app-shell__mobile-header")
        : page.locator(".app-shell__sidebar");
    await profile.getByRole("button", { name: "Профиль", exact: true }).click();
    await expect(page.getByRole("dialog")).toContainText(email);
    await page.getByRole("button", { name: "Выйти из аккаунта" }).click();
    await expect(page).toHaveURL(/\/login(?:\?returnTo=.*)?$/);
    expect(
      (await context.cookies()).find((c) => c.name === "rebuild_session"),
    ).toBeUndefined();
    await page.goto("/plan");
    await expect(page).toHaveURL(/\/login\?returnTo=/);
    await page.getByLabel("Электронная почта").fill(email);
    await page.locator("#password").fill("wrong-password");
    await page.getByRole("button", { name: "Войти", exact: true }).click();
    await expect(page.getByRole("alert")).toHaveText(
      "Неверный email или пароль.",
    );
    await page.locator("#password").fill(password);
    await page.getByRole("button", { name: "Войти", exact: true }).click();
    await expect(page).toHaveURL(/\/plan$/);
    await expect(
      page.getByRole("heading", { name: "Плана пока нет" }),
    ).toBeVisible();
    await page.screenshot({
      path: `artifacts/account-live-${width}.png`,
      fullPage: true,
    });
    await page.getByRole("link", { name: "Посмотреть пример плана" }).click();
    await expect(page).toHaveURL(/\/demo$/);
    await expect(page.locator(".home-recommendation")).toHaveCount(4);
    await page.getByRole("link", { name: "Мой аккаунт", exact: true }).click();
    await expect(
      page.getByRole("heading", { name: "Плана пока нет" }),
    ).toBeVisible();
  });
}
