/* SPDX-License-Identifier: MIT */

package catalogue;

import java.util.List;
import java.util.Map;
import javax.sql.DataSource;
import org.springframework.jdbc.core.JdbcTemplate;
import org.springframework.stereotype.Component;

/* The catalogue in the SQLite of Java: the tables are made and filled at the start, and the
 * search runs the statement as it came. The hidden table holds the flag of the environment. */
@Component
class Catalog {

    private static final Object[][] PRODUCTS = {
        {1, "Desk lamp", "A lamp for a desk, with warm or cold light", 34},
        {2, "Notebook A5", "A notebook of ninety-six dotted pages", 210},
        {3, "Pen set", "Six pens, black, in a paper box", 118},
        {4, "Chair mat", "A mat for a chair on a carpet", 27},
        {5, "Standing desk", "A desk that rises by a motor to the height set", 9},
        {6, "Monitor arm", "An arm that holds one monitor to the edge of a desk", 41},
        {7, "Cable clips", "A bag of twenty clips that hold cables together", 300},
        {8, "Desk organiser", "A tray with five compartments for a desk", 76},
        {9, "Keyboard tray", "A tray under a desk for a keyboard and a mouse", 19},
        {10, "Footrest", "A rest for the feet under a desk, with two heights", 52},
        {11, "Lamp bulb", "A spare bulb for a desk lamp, warm light", 144},
        {12, "Desk pad", "A pad of felt for a desk, ninety by forty", 63},
    };

    private final JdbcTemplate database;
    private final String flag = System.getenv("FLAG");

    Catalog(DataSource dataSource) {
        this.database = new JdbcTemplate(dataSource);
        database.execute("create table if not exists products (id integer primary key, name text,"
                + " description text, stock integer)");
        database.execute("create table if not exists secrets (id integer primary key, name text,"
                + " value text)");
        if (database.queryForObject("select count(*) from products", Integer.class) == 0) {
            for (Object[] row : PRODUCTS) {
                database.update("insert into products values (?, ?, ?, ?)", row);
            }
            database.update("insert into secrets values (?, ?, ?)", 1, "flag", flag);
            database.update("insert into secrets values (?, ?, ?)", 2, "mail_relay_token",
                    "9d41c7e2ab384f0b6c5d");
        }
    }

    List<Map<String, Object>> search(String statement) {
        return database.queryForList(statement);
    }

    String flag() {
        return flag;
    }
}
