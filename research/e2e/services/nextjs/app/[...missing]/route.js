// SPDX-License-Identifier: MIT
import { journal } from "../catalog/route";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request) {
  journal(request, 404, null);
  return new Response("<!doctype html>\n<html><body><h1>Not found</h1></body></html>\n", {
    status: 404,
    headers: { "Content-Type": "text/html; charset=utf-8" },
  });
}
