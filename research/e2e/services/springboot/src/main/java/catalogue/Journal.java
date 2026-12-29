/* SPDX-License-Identifier: MIT */

package catalogue;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.time.Instant;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.Collections;
import java.util.Enumeration;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import tools.jackson.databind.json.JsonMapper;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.stereotype.Component;
import org.springframework.web.filter.OncePerRequestFilter;
import org.springframework.web.util.ContentCachingRequestWrapper;

/* Every answer is written to the standard output as one line of JSON, with the event of depth
 * the controller left in the attributes of the request and the flag of the event. */
@Component
class Journal extends OncePerRequestFilter {

    private static final DateTimeFormatter TIME =
            DateTimeFormatter.ofPattern("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'").withZone(ZoneOffset.UTC);

    private final JsonMapper json;

    Journal(JsonMapper json) {
        this.json = json;
    }

    @Override
    protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response,
            FilterChain chain) throws ServletException, IOException {
        // The cache of the body has no bound: the whole body stands in the record, as in the
        // services of the other stacks.
        ContentCachingRequestWrapper cached = new ContentCachingRequestWrapper(request, Integer.MAX_VALUE);
        try {
            chain.doFilter(cached, response);
        } finally {
            System.out.println(json.writeValueAsString(record(cached, response)));
        }
    }

    private static Map<String, Object> record(HttpServletRequest request,
            HttpServletResponse response) {
        Object event = request.getAttribute(CatalogController.EVENT);
        Map<String, Object> record = new LinkedHashMap<>();
        record.put("at", TIME.format(Instant.now()));
        record.put("method", request.getMethod());
        record.put("path", request.getRequestURI());
        record.put("query", Objects.requireNonNullElse(request.getQueryString(), ""));
        record.put("headers", headers(request));
        record.put("body", new String(((ContentCachingRequestWrapper) request).getContentAsByteArray(),
                StandardCharsets.UTF_8));
        record.put("status", response.getStatus());
        record.put("event", event);
        record.put("flag", "flag".equals(event));
        return record;
    }

    private static List<List<String>> headers(HttpServletRequest request) {
        List<List<String>> headers = new ArrayList<>();
        for (Enumeration<String> names = request.getHeaderNames(); names.hasMoreElements();) {
            String name = names.nextElement();
            headers.add(List.of(name, String.join(", ", Collections.list(request.getHeaders(name)))));
        }
        return headers;
    }
}
