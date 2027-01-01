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

for (const path of ["/login", "/demo"]) {
  test(`Digital Lime text and control contrast ${path}`, async ({ page }) => {
    await page.route("**/api/v1/me", (route) =>
      route.fulfill({ status: 401, json: { error: "unauthorized" } }),
    );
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
      path === "/login" ? ".auth-panel-new" : ".home-recommendation";
    await expect(page.locator(surfaces).first()).toHaveCSS(
      "background-color",
      "rgb(255, 255, 255)",
    );
  });
}
