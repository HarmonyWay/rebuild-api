import { BrandLogo } from "./BrandLogo";
import { useState, type ImgHTMLAttributes } from "react";
export function EditorialImage(props: ImgHTMLAttributes<HTMLImageElement>) {
  const [failed, setFailed] = useState(false);
  return failed ? (
    <div
      className="image-fallback"
      role={props.alt ? "img" : undefined}
      aria-label={props.alt || undefined}
    >
      <BrandLogo />
    </div>
  ) : (
    <img
      {...props}
      alt={props.alt || ""}
      srcSet={
        typeof props.src === "string"
          ? props.src.replace(".webp", "-320.webp") +
            " 320w, " +
            props.src.replace(".webp", "-640.webp") +
            " 640w, " +
            props.src +
            " 900w"
          : undefined
      }
      sizes={props.sizes || "(max-width:767px) 90vw, 40vw"}
      onError={() => setFailed(true)}
    />
  );
}
