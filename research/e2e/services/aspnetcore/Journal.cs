/* SPDX-License-Identifier: MIT */

// Every answer is written to the standard output as one line of JSON, with the event of depth the
// endpoint left in the items of the request and the flag of the event.

using System.Globalization;
using System.Text;
using System.Text.Json;

namespace Catalogue;

static class Journal
{
    public const string Event = "catalogue.event";

    public static async Task Write(HttpContext context, RequestDelegate next)
    {
        context.Request.EnableBuffering();
        try
        {
            await next(context);
        }
        finally
        {
            Console.WriteLine(JsonSerializer.Serialize(await Record(context)));
        }
    }

    private static async Task<Dictionary<string, object?>> Record(HttpContext context)
    {
        var request = context.Request;
        request.Body.Seek(0, SeekOrigin.Begin);
        using var reader = new StreamReader(request.Body, Encoding.UTF8, leaveOpen: true);
        var depth = context.Items[Event] as string;
        return new Dictionary<string, object?>
        {
            ["at"] = DateTimeOffset.UtcNow.ToString("yyyy-MM-dd'T'HH:mm:ss.fff'Z'", CultureInfo.InvariantCulture),
            ["method"] = request.Method,
            ["path"] = request.Path.ToString(),
            ["query"] = request.QueryString.Value ?? string.Empty,
            ["headers"] = request.Headers.Select(pair => new[] { pair.Key, string.Join(", ", pair.Value.ToArray()) }).ToList(),
            ["body"] = await reader.ReadToEndAsync(),
            ["status"] = context.Response.StatusCode,
            ["event"] = depth,
            ["flag"] = depth == "flag",
        };
    }
}
