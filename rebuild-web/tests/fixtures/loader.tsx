import { useState } from "react";
import { createRoot } from "react-dom/client";
import { RebuildLoader } from "../../src/RebuildLoader";
import "@fontsource-variable/manrope";
import "@fontsource-variable/unbounded";
import "../../src/colors.css";
import "../../src/style.css";
import "../../src/edition.css";
import "../../src/typography.css";

function Preview() {
  const [pending, setPending] = useState(true);
  return (
    <div style={{ width: 280 }}>
      {pending &&
        (["light", "dark"] as const).flatMap((variant) =>
          (["sm", "md", "lg"] as const).map((size) => (
            <RebuildLoader
              key={`${variant}-${size}`}
              variant={variant}
              size={size}
            />
          )),
        )}
      <button onClick={() => setPending(false)}>Complete operation</button>
    </div>
  );
}

createRoot(document.getElementById("root")!).render(<Preview />);
