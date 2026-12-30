import { test, expect } from "@playwright/test";
for (const width of [390, 1440])
  for (const path of ["/", "/plan"])
    test(`dialog is centered ${width} ${path}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.goto(path);
      await page
        .getByRole("button", {
          name: path === "/" ? "Войти" : "Открыть полный план",
          exact: true,
        })
        .click();
      const dialog = page.getByRole("dialog");
      await expect(dialog).toBeVisible();
      await expect
        .poll(async () => {
          const box = await dialog.boundingBox();
          if (!box) return Infinity;
          return Math.max(
            Math.abs(box.x + box.width / 2 - width / 2),
            Math.abs(box.y + box.height / 2 - 450),
          );
        })
        .toBeLessThanOrEqual(1);
    });

test("page navigation resets scroll and recommendation links keep their target", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Посмотреть весь пример →" }).click();
  await expect(page).toHaveURL(/\/plan$/);
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(0);
  await page.locator(".app-shell__sidebar .app-shell__brand").click();
  await expect(page).toHaveURL(/\/$/);
  await expect.poll(() => page.evaluate(() => window.scrollY)).toBe(0);
  await page.getByRole("button", { name: /Стрижка/ }).click();
  await page.getByRole("link", { name: /Посмотреть пример плана/ }).click();
  await expect(page).toHaveURL(/#hair-recommendation$/);
  await expect
    .poll(async () => {
      const box = await page.locator("#hair-recommendation").boundingBox();
      return box ? Math.abs(box.y) : Infinity;
    })
    .toBeLessThan(100);
});

for (const width of [320, 390, 768, 1440, 1920])
  for (const path of ["/", "/plan"])
    test(`layout ${width} ${path}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.goto(path);
      await page.evaluate(() => document.fonts.ready);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBeTruthy();
      await page.emulateMedia({ reducedMotion: "reduce" });
      await page
        .locator("img")
        .evaluateAll((images) =>
          images.forEach((img) => (img.loading = "eager")),
        );
      await expect
        .poll(() =>
          page
            .locator("img")
            .evaluateAll((images) => images.every((img) => img.complete)),
        )
        .toBeTruthy();
      await page.screenshot({
        path: `artifacts/${path === "/" ? "landing" : "plan"}-${width}.png`,
        fullPage: true,
      });
    });
test("all goals lead to the selected recommendation and support history", async ({
  page,
}) => {
  for (const [name, id] of [
    ["Уход за кожей", "skin"],
    ["Стрижка", "hair"],
    ["Гардероб", "style"],
    ["Привычки", "habits"],
  ]) {
    await page.goto("/");
    await page.getByRole("button", { name: new RegExp(name) }).click();
    await expect(
      page.getByRole("button", { name: new RegExp(name) }),
    ).toHaveAttribute("aria-pressed", "true");
    await page.getByRole("link", { name: /Посмотреть пример плана/ }).click();
    await expect(page).toHaveURL(new RegExp("goal=" + id));
    await expect(page.locator(".selected-goal")).toHaveAttribute(
      "id",
      id + "-recommendation",
    );
    await page.goBack();
    await expect(page.locator(".goal-cover")).toBeVisible();
    await page.goForward();
    await expect(page.locator(".selected-goal")).toBeVisible();
  }
});
test("auth is a demo dialog with focus return", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.getByLabel("Электронная почта").fill("reader@example.com");
  await page.getByLabel("Пароль", { exact: true }).fill("password123");
  await page.getByRole("button", { name: "Продолжить" }).click();
  await expect(page.getByRole("status")).toContainText("не отправлены");
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).not.toBeVisible();
  await expect(
    page.getByRole("button", { name: "Войти", exact: true }),
  ).toBeFocused();
});
test("animation settles and reduced motion disables it", async ({ page }) => {
  await page.goto("/");
  await expect
    .poll(() =>
      page
        .locator(".goal-photo")
        .evaluateAll((ns) =>
          ns.every((n) =>
            n.getAnimations().every((a) => a.playState === "finished"),
          ),
        ),
    )
    .toBeTruthy();
  await page.emulateMedia({ reducedMotion: "reduce" });
  await expect(page.locator(".goal-photo").first()).toHaveCSS(
    "animation-name",
    "none",
  );
});
test("keyboard selection and unknown goals", async ({ page }) => {
  await page.goto("/");
  const button = page.getByRole("button", { name: /Стрижка/ });
  await button.focus();
  await page.keyboard.press("Enter");
  await expect(button).toHaveAttribute("aria-pressed", "true");
  await page.goto("/plan?goal=unknown");
  await expect(page.locator(".selected-goal")).toHaveCount(0);
});

test("theme persists across navigation and reload", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Включить тёмную тему" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page
    .getByRole("link", { name: "Пример плана", exact: false })
    .first()
    .click();
  await expect(
    page.getByRole("button", { name: "Включить светлую тему" }),
  ).toBeVisible();
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "dark");
  await page.getByRole("button", { name: "Включить светлую тему" }).click();
  await expect(page.locator("html")).toHaveAttribute("data-theme", "light");
});
for (const width of [320, 390, 768, 1440, 1920])
  for (const path of ["/", "/plan"])
    test(`dark layout ${width} ${path}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.addInitScript(() =>
        localStorage.setItem("rebuild-theme", "dark"),
      );
      await page.goto(path);
      await page.emulateMedia({ reducedMotion: "reduce" });
      await page.evaluate(() => document.fonts.ready);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth <= innerWidth,
        ),
      ).toBeTruthy();
      await page
        .locator("img")
        .evaluateAll((ns) => ns.forEach((n) => (n.loading = "eager")));
      await expect
        .poll(() =>
          page.locator("img").evaluateAll((ns) => ns.every((n) => n.complete)),
        )
        .toBeTruthy();
      await page.screenshot({
        path: `artifacts/dark-${path === "/" ? "landing" : "plan"}-${width}.png`,
        fullPage: true,
      });
    });
