// SPDX-License-Identifier: MIT
import { headers } from "next/headers";

export default async function Home() {
  const list = await headers();
  const record = {
    at: new Date().toISOString(),
    method: "GET",
    path: "/",
    query: "",
    headers: [...list.entries()],
    body: "",
    status: 200,
    event: null,
    flag: false,
  };
  process.stdout.write(JSON.stringify(record) + "\n");
  return (
    <main>
      <h1>Example Corp</h1>
      <ul>
        <li>
          <a href="/catalog">Catalogue</a>
        </li>
      </ul>
    </main>
  );
}
