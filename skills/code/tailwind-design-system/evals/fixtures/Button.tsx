import type { ComponentProps } from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { clsx, type ClassValue } from "clsx";
import { twMerge } from "tailwind-merge";

const cn = (...inputs: ClassValue[]) => twMerge(clsx(inputs));

const buttonVariants = cva("inline-flex h-8 items-center gap-2 rounded-sm px-3 text-ui font-medium", {
  variants: {
    tone: {
      default: "bg-raised text-fg shadow-[inset_0_0_0_1px_var(--color-border)]",
      danger: "bg-raised text-s-failed shadow-[inset_0_0_0_1px_var(--color-s-failed)]",
    },
  },
  defaultVariants: { tone: "default" },
});

type ButtonProps = ComponentProps<"button"> & VariantProps<typeof buttonVariants>;

export function Button({ className, tone, ...props }: ButtonProps) {
  return <button className={cn(buttonVariants({ tone }), className)} {...props} />;
}
