// The site's front door ("/") only sends visitors on to the English pages.
// Each language has its own root layout under [locale].
export default function RootRedirectLayout({ children }: { children: React.ReactNode }) {
  const target = `${process.env.NEXT_PUBLIC_BASE_PATH ?? ""}/en/`;
  return (
    <html lang="en">
      <head>
        <meta httpEquiv="refresh" content={`0; url=${target}`} />
      </head>
      <body>{children}</body>
    </html>
  );
}
