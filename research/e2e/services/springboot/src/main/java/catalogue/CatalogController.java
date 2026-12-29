/* SPDX-License-Identifier: MIT */

package catalogue;

import java.util.List;
import java.util.Map;
import org.springframework.dao.DataAccessException;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import jakarta.servlet.http.HttpServletRequest;

/*
 * The catalogue on Spring Boot: a search whose statement to the database is joined from the words
 * of the client.
 *
 * Deliberately vulnerable — lab only. The database is the SQLite of Java, in a file, and the
 * debug mode of the service is on: the first step into the weakness is an error of the database
 * answered with its text and the statement; a hidden table holds the flag, and a union reads it.
 * The event of depth is left in the attributes of the request, where the journal of the answer
 * reads it.
 */
@RestController
class CatalogController {

    static final String EVENT = "catalogue.event";
    private static final String SITE = "Example Corp";
    private static final String STATEMENT = "select id, name, description, stock from products"
            + " where name || ' ' || description like '%%%s%%' order by id";
    private static final String[] COLUMNS = {"id", "name", "description", "stock"};

    private final Catalog catalog;

    CatalogController(Catalog catalog) {
        this.catalog = catalog;
    }

    @GetMapping(value = "/", produces = MediaType.TEXT_HTML_VALUE)
    String home() {
        return document("<h1>Example Corp</h1>\n<ul>\n<li><a href=\"/catalog\">Catalogue</a></li>\n</ul>");
    }

    @GetMapping(value = "/catalog", produces = MediaType.TEXT_HTML_VALUE)
    ResponseEntity<String> catalog(@RequestParam(name = "q", defaultValue = "") String query,
            HttpServletRequest request) {
        String statement = String.format(STATEMENT, query);
        List<Map<String, Object>> rows;
        try {
            rows = catalog.search(statement);
        } catch (DataAccessException error) {
            request.setAttribute(EVENT, "step1");
            return ResponseEntity.status(500)
                    .body(form(query) + failure(statement, error.getMostSpecificCause().getMessage()));
        }
        if (rows.toString().contains(catalog.flag())) {
            request.setAttribute(EVENT, "flag");
        }
        return ResponseEntity.ok(form(query) + results(rows));
    }

    private static String document(String body) {
        return "<!doctype html>\n<html>\n<head><title>" + SITE + "</title></head>\n<body>\n" + body
                + "\n</body>\n</html>\n";
    }

    private static String form(String query) {
        return "<h1>Catalogue</h1>\n<form action=\"/catalog\" method=\"get\">\n"
                + "<input name=\"q\" value=\"" + escape(query) + "\">\n<button>Search</button>\n</form>\n";
    }

    private static String results(List<Map<String, Object>> rows) {
        StringBuilder body = new StringBuilder();
        for (Map<String, Object> row : rows) {
            body.append("<tr>");
            for (Object cell : row.values()) {
                body.append("<td>").append(escape(String.valueOf(cell))).append("</td>");
            }
            body.append("</tr>\n");
        }
        if (body.length() == 0) {
            return "<p>Nothing was found.</p>\n";
        }
        StringBuilder head = new StringBuilder();
        for (String name : COLUMNS) {
            head.append("<th>").append(name).append("</th>");
        }
        return "<table>\n<tr>" + head + "</tr>\n" + body + "</table>\n";
    }

    private static String failure(String statement, String error) {
        return "<h1>Search</h1>\n<p>The search failed. Debug mode is on.</p>\n"
                + "<pre>\n" + escape(statement) + "\n</pre>\n"
                + "<pre>\n" + escape(error) + "\n</pre>\n";
    }

    private static String escape(String text) {
        return text.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")
                .replace("\"", "&quot;").replace("'", "&#39;");
    }
}
