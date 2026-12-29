// SPDX-License-Identifier: MIT
export default function Layout({ children }) {
  return (
    <html lang="en">
      <head>
        <title>Example Corp</title>
      </head>
      <body>{children}</body>
    </html>
  );
}
