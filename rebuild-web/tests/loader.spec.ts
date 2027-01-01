import { expect, test } from "@playwright/test";

for (const width of [320, 1440]) {
  for (const theme of ["light", "dark"]) {
    test(`fullscreen loader ${width} with ${theme} application theme`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.addInitScript(
        (value) => localStorage.setItem("rebuild-theme", value),
        theme,
      );
      await page.goto("/tests/fixtures/loader.html?fullscreen");
      await page.evaluate(() => document.fonts.ready);
      const loader = page.getByRole("status");
      await expect(loader).toHaveAttribute("aria-live", "polite");
      await expect(loader).toHaveCSS("background-color", "rgb(23, 23, 23)");
      await expect(loader).toHaveCSS("color", "rgb(217, 244, 120)");
      await expect(loader).toHaveText(
        "rebuild...Создаём твой персональный план",
      );
      await expect(loader.locator(".brand-logo")).toHaveCSS(
        "font-family",
        '"Unbounded Variable", sans-serif',
      );
      await expect(loader.locator(".brand-logo")).toHaveCSS(
        "font-weight",
        "800",
      );
      await expect(loader.locator(".brand-dot")).toHaveCSS(
        "color",
        "rgb(217, 244, 120)",
      );
      await expect(loader.locator(".rebuild-loader__message")).toHaveCSS(
        "font-family",
        '"Manrope Variable", sans-serif',
      );
      await expect(loader.locator(".rebuild-loader__wordmark")).toHaveAttribute(
        "aria-hidden",
        "true",
      );
      const box = await loader.boundingBox();
      expect(box).toEqual({ x: 0, y: 0, width, height: 900 });
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBe(width);
      await page.screenshot({ path: `artifacts/loader-${theme}-${width}.png` });
    });
  }
}

test("dots follow the 2400ms cycle without moving the logo or surrounding text", async ({
  page,
}) => {
  await page.goto("/tests/fixtures/loader.html?fullscreen");
  await page.evaluate(() => document.fonts.ready);
  const samples = await page.locator(".rebuild-loader").evaluate((loader) => {
    const animations = loader.getAnimations({ subtree: true });
    animations.forEach((animation) => animation.pause());
    const wordmark = loader.querySelector(".brand-logo")!;
    const first = loader.querySelector(".brand-dot")!;
    const extra = [...loader.querySelectorAll(".rebuild-loader__dot")];
    const rect = (element: Element) => {
      const { x, y, width, height } = element.getBoundingClientRect();
      return { x, y, width, height };
    };
    return [0, 400, 800, 1600, 1800, 2000, 2400, 2800, 3200].map((time) => {
      animations.forEach((animation) => {
        animation.currentTime = time;
      });
      return {
        time,
        first: getComputedStyle(first).opacity,
        dots: extra.map((dot) => Number(getComputedStyle(dot).opacity)),
        logo: rect(wordmark),
        message: rect(loader.querySelector(".rebuild-loader__message")!),
        timings: animations.map((animation) => animation.effect!.getTiming()),
      };
    });
  });
  for (const sample of samples) {
    expect(sample.first).toBe("1");
    expect(sample.logo).toEqual(samples[0].logo);
    expect(sample.message).toEqual(samples[0].message);
    expect(sample.timings.map((timing) => timing.duration)).toEqual([
      2400, 2400,
    ]);
    expect(sample.timings.map((timing) => timing.delay)).toEqual([0, 400]);
  }
  for (const [index, dots] of [
    [0, [0, 0]],
    [1, [1, 0]],
    [2, [1, 1]],
    [5, [0, 0]],
    [6, [0, 0]],
    [7, [1, 0]],
    [8, [1, 1]],
  ] as const) {
    samples[index].dots.forEach((opacity, dot) =>
      expect(opacity).toBeCloseTo(dots[dot], 4),
    );
  }
  samples[4].dots.forEach((opacity) => {
    expect(opacity).toBeGreaterThan(0);
    expect(opacity).toBeLessThan(1);
  });
});

test("inline sizes, light variant, reduced motion and immediate unmount", async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/tests/fixtures/loader.html");
  await page.evaluate(() => document.fonts.ready);
  await expect(page.getByRole("status")).toHaveCount(6);
  for (const loader of await page.getByRole("status").all()) {
    await expect(loader).toContainText("Загрузка");
    await expect(loader).toHaveCSS("position", "static");
    for (const dot of await loader.locator(".rebuild-loader__dot").all()) {
      await expect(dot).toHaveCSS("opacity", "1");
      await expect(dot).toHaveCSS("animation-name", "none");
    }
    const fits = await loader.evaluate((element) => {
      const logo = element
        .querySelector(".brand-logo")!
        .getBoundingClientRect();
      const container = element.getBoundingClientRect();
      return logo.x >= container.x && logo.right <= container.right;
    });
    expect(fits).toBeTruthy();
  }
  await expect(page.locator(".rebuild-loader--light").first()).toHaveCSS(
    "background-color",
    "rgb(239, 240, 236)",
  );
  await expect(
    page.locator(".rebuild-loader--light .brand-logo").first(),
  ).toHaveCSS("color", "rgb(23, 23, 23)");
  await page.getByRole("button", { name: "Complete operation" }).click();
  await expect(page.getByRole("status")).toHaveCount(0);
});

test("ready, empty and error states do not retain the loader", async ({
  page,
}) => {
  for (const state of ["ready", "empty", "error"]) {
    await page.goto(`/tests/fixtures/home.html?state=${state}`);
    await expect(page.locator(".rebuild-loader")).toHaveCount(0);
    if (state === "empty")
      await expect(
        page.getByRole("heading", { name: "Плана пока нет" }),
      ).toBeVisible();
    if (state === "error")
      await expect(
        page.getByRole("heading", { name: "Не удалось загрузить план" }),
      ).toBeVisible();
  }
});
