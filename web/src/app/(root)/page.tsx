import { withBase } from "@/lib/base";

export default function RootRedirect() {
  return (
    <p>
      <a href={withBase("/en/")}>Open Hwatu Arena</a>
    </p>
  );
}
