import type { ComponentProps } from "react";
import { Slot } from "@radix-ui/react-slot";
import { cva } from "class-variance-authority";

// Local shadcn/ui button. Shared styling lives in style.css.
const buttonVariants = cva("action", {
  variants: { variant: { default: "primary", secondary: "secondary" } },
});
export function Button({
  asChild = false,
  variant = "default",
  className,
  ...props
}: ComponentProps<"button"> & { asChild?: boolean; variant?: "default" | "secondary" }) {
  const Element = asChild ? Slot : "button";
  return <Element className={buttonVariants({ variant, className })} {...props} />;
}
