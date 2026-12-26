import type { ComponentProps } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva } from "class-variance-authority";

const button = cva("action", {
  variants: { variant: { default: "primary", outline: "outline-action" } },
});

export function Button({
  asChild,
  variant = "default",
  className,
  ...props
}: ComponentProps<"button"> & { asChild?: boolean; variant?: "default" | "outline" }) {
  const Element = asChild ? Slot : "button";
  return <Element className={button({ variant, className })} {...props} />;
}
