export default function RootRedirect() {
  return (
    <p>
      <a href={`${process.env.NEXT_PUBLIC_BASE_PATH ?? ""}/en/`}>Open Hwatu Arena</a>
    </p>
  );
}
