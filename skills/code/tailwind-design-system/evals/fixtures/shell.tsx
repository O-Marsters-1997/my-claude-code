import type { JSX } from "@solidjs/web";

export function Shell(props: { title: string; children?: JSX.Element }) {
  return (
    <div class="min-h-screen bg-canvas text-fg">
      <header class="mx-auto flex h-[52px] max-w-[1120px] items-center px-[18px]">
        <h1 class="text-ui font-[590]">{props.title}</h1>
      </header>
      <main class="mx-auto max-w-[1100px] px-5 py-6">{props.children}</main>
    </div>
  );
}
