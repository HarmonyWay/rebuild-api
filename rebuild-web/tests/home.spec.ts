import { expect, test } from "@playwright/test";

for (const width of [320, 390, 768, 1024, 1440]) {
  test(`home composition and photos ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 1000 });
    await page.goto("/demo");
    await page.evaluate(() => document.fonts.ready);
    await expect(
      page.getByRole("heading", { name: "Привет!", exact: true }),
    ).toBeVisible();
    await expect(
      page.getByRole("heading", { name: "Твои рекомендации" }),
    ).toBeVisible();
    await expect(page.locator(".home-recommendation")).toHaveCount(4);
    await expect
      .poll(() =>
        page
          .locator(".home-recommendation img")
          .evaluateAll(
            (images: HTMLImageElement[]) =>
              images.length === 4 &&
              images.every((image) => image.complete && image.naturalWidth > 0),
          ),
      )
      .toBeTruthy();
    expect(
      await page.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    ).toBeTruthy();
    const bento = await page
      .locator(".home-bento")
      .evaluate(
        (element) =>
          getComputedStyle(element).gridTemplateColumns.split(" ").length,
      );
    expect(bento).toBe(width < 768 ? 1 : 2);
    const cards = await page
      .locator(".home-recommendations__grid")
      .evaluate(
        (element) =>
          getComputedStyle(element).gridTemplateColumns.split(" ").length,
      );
    expect(cards).toBe(width < 768 ? 1 : 2);
    const primary = page.getByRole("link", {
      name: "Открыть уход",
      exact: true,
    });
    await expect(primary).toHaveCSS("background-color", "rgb(23, 23, 23)");
    await expect(primary).toHaveCSS("color", "rgb(255, 255, 255)");
    await expect(page.locator(".home-next-step")).toHaveCSS(
      "background-color",
      "rgb(217, 244, 120)",
    );
    if (width < 1024)
      await expect(
        page.getByRole("button", { name: "Открыть меню" }),
      ).toBeVisible();
    else await expect(page.locator(".app-shell__sidebar")).toBeVisible();
    await page.screenshot({
      path: `artifacts/home-${width}.png`,
      fullPage: true,
    });
  });
}

test("mobile navigation closes on Escape, returns focus and opens real chapters", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto("/demo");
  const menu = page.getByRole("button", { name: "Открыть меню" });
  await menu.click();
  await expect(
    page.getByRole("link", { name: "Обзор", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(menu).toBeFocused();
  await expect(page.locator("#home-mobile-menu")).toBeHidden();
  await menu.click();
  await page
    .locator("#home-mobile-menu")
    .getByRole("link", { name: "Стрижка", exact: true })
    .click();
  await expect(page).toHaveURL(/goal=hair#hair-recommendation$/);
  await expect(page.locator("#hair-recommendation")).toBeInViewport();
  await page.goBack();
  await expect(
    page.getByRole("heading", { name: "Твои рекомендации" }),
  ).toBeVisible();
  await expect(page.locator("#home-mobile-menu")).toBeHidden();
});

test("overview cards and next step keep all free recommendations reachable", async ({
  page,
}) => {
  for (const [title, id] of [
    ["Уход за кожей", "skin"],
    ["Стрижка", "hair"],
    ["Гардероб", "style"],
    ["Привычки", "habits"],
  ]) {
    await page.goto("/demo");
    await page
      .locator(".home-recommendation")
      .filter({ has: page.getByRole("heading", { name: title }) })
      .click();
    await expect(page).toHaveURL(
      new RegExp(`goal=${id}#${id}-recommendation$`),
    );
    await expect(page.locator(`#${id}-recommendation`)).toBeInViewport();
  }
  await page.goto("/demo");
  await page.getByRole("link", { name: "Открыть уход", exact: true }).click();
  await expect(page).toHaveURL(/goal=skin#skin-recommendation$/);
});

test("full plan dialog leaves free content available and returns keyboard focus", async ({
  page,
}) => {
  await page.goto("/demo");
  const cta = page.getByRole("button", {
    name: "Открыть полный план",
    exact: true,
  });
  await cta.focus();
  await page.keyboard.press("Enter");
  await expect(
    page.getByRole("dialog", { name: "От совета к системе" }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(cta).toBeFocused();
  await expect(page.locator(".home-recommendation")).toHaveCount(4);
});

test("profile data and purchased state come from the supplied model", async ({
  page,
}) => {
  await page.goto("/tests/fixtures/home.html");
  await expect(
    page.getByRole("heading", { name: "Привет, Мария!" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Твой полный план", exact: true }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Открыть полный план", exact: true }),
  ).toHaveAttribute("href", "/plan?view=details#chapters");
  await expect(page.locator(".home-recommendation")).toHaveCount(4);
  await page.getByRole("button", { name: "Мария", exact: true }).click();
  await expect(page.getByRole("dialog", { name: "Мария" })).toContainText(
    "reader@example.com",
  );
});

test("empty and error states call the supplied operation handlers", async ({
  page,
}) => {
  await page.goto("/tests/fixtures/home.html?state=empty");
  await page.getByRole("button", { name: "Пройти анкету" }).click();
  await expect(page.getByRole("status")).toHaveText("Questionnaire requested");
  await page.goto("/tests/fixtures/home.html?state=error");
  await page.getByRole("button", { name: "Повторить попытку" }).click();
  await expect(
    page.getByRole("heading", { name: "Твои рекомендации" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Не удалось загрузить план" }),
  ).toHaveCount(0);
});

test("unavailable photos retain card geometry and links", async ({ page }) => {
  await page.route("**/images/**", (route) => route.abort());
  await page.goto("/demo");
  await expect(
    page.locator(".home-recommendation .image-fallback"),
  ).toHaveCount(4);
  await expect(page.locator(".home-recommendation").first()).toHaveAttribute(
    "href",
    "/demo?goal=skin#skin-recommendation",
  );
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  ).toBeTruthy();
});

test("skip link keeps the overview and focuses its content", async ({
  page,
}) => {
  await page.goto("/demo");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "К содержимому" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.locator("#home-content")).toBeFocused();
  await expect(
    page.getByRole("heading", { name: "Твои рекомендации" }),
  ).toBeVisible();
  await expect(page.locator(".plan-spread")).toHaveCount(0);
});

for (const width of [320, 1440]) {
  test(`photos reserve their space before loading ${width}`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 1000 });
    let releaseImages!: () => void;
    const imagesReady = new Promise<void>((resolve) => {
      releaseImages = resolve;
    });
    await page.route("**/images/**", async (route) => {
      await imagesReady;
      await route.continue();
    });
    await page.goto("/demo", { waitUntil: "domcontentloaded" });
    await page.evaluate(() => document.fonts.ready);
    const geometry = () =>
      page
        .locator(".home-recommendation, .home-full-plan")
        .evaluateAll((elements) =>
          elements.map((element) => {
            const { x, y, width, height } = element.getBoundingClientRect();
            return { x, y, width, height };
          }),
        );
    const before = await geometry();
    releaseImages();
    await expect
      .poll(() =>
        page
          .locator(".home-recommendation img")
          .evaluateAll((images: HTMLImageElement[]) =>
            images.every((image) => image.complete && image.naturalWidth > 0),
          ),
      )
      .toBeTruthy();
    expect(await geometry()).toEqual(before);
  });
}
