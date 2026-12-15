import type { JSX } from "@solidjs/web";
import { tv } from "tailwind-variants";

export const badge = tv({
  base: "inline-flex h-[22px] items-center gap-1.5 rounded-sm px-2 text-ui whitespace-nowrap",
  variants: {
    tone: {
      neutral: "bg-surface-2 text-fg-2",
      failed: "bg-s-failed-soft text-[color-mix(in_oklab,var(--color-s-failed),var(--color-ink)_15%)]",
      done: "bg-s-done-soft text-[color-mix(in_oklab,var(--color-s-done),var(--color-ink)_30%)]",
    },
    pill: { true: "rounded-pill" },
  },
  defaultVariants: { tone: "neutral" },
});

type BadgeProps = {
  tone?: "neutral" | "failed" | "done";
  pill?: boolean;
  class?: string;
  children?: JSX.Element;
};

export function Badge({ tone, pill, class: cls, children }: BadgeProps) {
  return (
    <span class={`${badge({ tone, pill })} ${cls ?? ""} [&_.glyph::before]:size-3 [&_.glyph::before]:p-[1.5px]`}>
      {children}
    </span>
  );
}
