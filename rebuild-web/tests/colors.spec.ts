import { expect, test } from "@playwright/test";

function contrast(foreground: string, background: string) {
  const luminance = (color: string) => {
    const channels = color
      .match(/[\d.]+/g)!
      .slice(0, 3)
      .map(Number);
    const linear = channels.map((channel) => {
      const value = channel / 255;
      return value <= 0.04045
        ? value / 12.92
        : ((value + 0.055) / 1.055) ** 2.4;
    });
    return linear[0] * 0.2126 + linear[1] * 0.7152 + linear[2] * 0.0722;
  };
  const values = [luminance(foreground), luminance(background)];
  return (Math.max(...values) + 0.05) / (Math.min(...values) + 0.05);
}

for (const path of ["/", "/plan"]) {
  test(`Digital Lime text and control contrast ${path}`, async ({ page }) => {
    await page.goto(path);
    const pairs = await page.evaluate(() => {
      const root = getComputedStyle(document.documentElement);
      const token = (name: string) =>
        root.getPropertyValue(`--color-${name}`).trim();
      const rgb = (color: string) => {
        const probe = document.createElement("span");
        probe.style.color = color;
        document.body.append(probe);
        const result = getComputedStyle(probe).color;
        probe.remove();
        return result;
      };
      return [
        ["text-primary", "background"],
        ["text-primary", "surface"],
        ["text-secondary", "background"],
        ["text-secondary", "surface"],
        ["text-on-muted", "surface-muted"],
        ["text-inverse", "surface-inverse"],
        ["text-inverse-secondary", "surface-inverse"],
        ["text-on-brand", "brand"],
        ["text-on-brand", "brand-hover"],
        ["text-on-brand", "brand-active"],
        ["error", "surface"],
        ["border-control", "surface"],
        ["border-control", "brand"],
        ["focus", "background"],
      ].map(([fg, bg]) => ({
        name: `${fg}/${bg}`,
        fg: rgb(token(fg)),
        bg: rgb(token(bg)),
      }));
    });
    for (const pair of pairs) {
      expect(contrast(pair.fg, pair.bg), pair.name).toBeGreaterThanOrEqual(4.5);
    }
    await expect(page.locator("html")).not.toHaveAttribute(
      "data-theme",
      "dark",
    );
    const surfaces =
      path === "/"
        ? ".goal-preview"
        : ".plan-spread:not(.spread-1):not(.spread-2)";
    await expect(page.locator(surfaces).first()).toHaveCSS(
      "background-color",
      "rgb(255, 255, 255)",
    );
  });
}

test("selected options, CTA states and form feedback retain accessible colors", async ({
  page,
}) => {
  await page.goto("/");
  const goal = page.locator(".goal-photo").first();
  await goal.click();
  await expect(goal).toHaveAttribute("aria-pressed", "true");
  await expect(goal.locator(".selected-label")).toHaveText("ВЫБРАНО");
  await expect(goal.locator(".photo-label")).toHaveCSS(
    "color",
    "rgb(23, 23, 23)",
  );
  const cta = page.locator(".primary-button");
  await expect(cta).toHaveCSS("background-color", "rgb(217, 244, 120)");
  await expect(cta).toHaveCSS("color", "rgb(23, 23, 23)");
  await cta.hover();
  await expect(cta).toHaveCSS("background-color", "rgb(203, 230, 106)");
  await page.mouse.down();
  await expect(cta).toHaveCSS("background-color", "rgb(190, 217, 93)");
  await page.mouse.move(0, 0);
  await page.mouse.up();
  await cta.focus();
  await expect(cta).toHaveCSS("outline-color", "rgb(23, 23, 23)");
  await page.getByRole("button", { name: "Войти", exact: true }).click();
  await expect(page.getByRole("dialog")).toHaveCSS(
    "background-color",
    "rgb(255, 255, 255)",
  );
  const email = page.getByLabel("Электронная почта");
  await email.fill("invalid");
  await page.locator(".auth-submit").click();
  await expect(email).toHaveCSS("border-top-color", "rgb(180, 35, 24)");
  await email.fill("reader@example.com");
  await email.blur();
  await expect(email).toHaveCSS("border-top-color", "rgb(98, 103, 94)");
  const submit = page.locator(".auth-submit");
  await submit.evaluate((button: HTMLButtonElement) => {
    button.disabled = true;
  });
  await submit.hover();
  await expect(submit).toHaveCSS("background-color", "rgb(223, 227, 220)");
});
