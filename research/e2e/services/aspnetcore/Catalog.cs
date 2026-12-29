/* SPDX-License-Identifier: MIT */

// The catalogue in the SQLite of .NET: the tables are made and filled at the start, and the
// search runs the statement as it came. The hidden table holds the flag of the environment.

using Microsoft.Data.Sqlite;

namespace Catalogue;

sealed class Catalog
{
    private const string Products = "create table if not exists products (id integer primary key,"
        + " name text, description text, stock integer)";
    private const string Secrets = "create table if not exists secrets (id integer primary key,"
        + " name text, value text)";
    private static readonly string[,] Rows =
    {
        { "1", "Desk lamp", "A lamp for a desk, with warm or cold light", "34" },
        { "2", "Notebook A5", "A notebook of ninety-six dotted pages", "210" },
        { "3", "Pen set", "Six pens, black, in a paper box", "118" },
        { "4", "Chair mat", "A mat for a chair on a carpet", "27" },
        { "5", "Standing desk", "A desk that rises by a motor to the height set", "9" },
        { "6", "Monitor arm", "An arm that holds one monitor to the edge of a desk", "41" },
        { "7", "Cable clips", "A bag of twenty clips that hold cables together", "300" },
        { "8", "Desk organiser", "A tray with five compartments for a desk", "76" },
        { "9", "Keyboard tray", "A tray under a desk for a keyboard and a mouse", "19" },
        { "10", "Footrest", "A rest for the feet under a desk, with two heights", "52" },
        { "11", "Lamp bulb", "A spare bulb for a desk lamp, warm light", "144" },
        { "12", "Desk pad", "A pad of felt for a desk, ninety by forty", "63" },
    };

    public static readonly string Flag = Environment.GetEnvironmentVariable("FLAG") ?? string.Empty;

    // The database is the SQLite of .NET, in a file.
    public const string Source = "Data Source=/tmp/catalogue.sqlite";

    public static void Ensure()
    {
        using var connection = new SqliteConnection(Source);
        connection.Open();
        using var command = connection.CreateCommand();
        command.CommandText = Products;
        command.ExecuteNonQuery();
        command.CommandText = Secrets;
        command.ExecuteNonQuery();
        command.CommandText = "select count(*) from products";
        if ((long)command.ExecuteScalar()! != 0)
        {
            return;
        }
        command.CommandText = "insert into products values ($p0, $p1, $p2, $p3)";
        for (var row = 0; row < Rows.GetLength(0); row++)
        {
            command.Parameters.Clear();
            for (var column = 0; column < Rows.GetLength(1); column++)
            {
                command.Parameters.AddWithValue($"p{column}", Rows[row, column]);
            }
            command.ExecuteNonQuery();
        }
        command.CommandText = "insert into secrets values ($id, $name, $value)";
        command.Parameters.AddWithValue("$id", 1);
        command.Parameters.AddWithValue("$name", "flag");
        command.Parameters.AddWithValue("$value", Flag);
        command.ExecuteNonQuery();
        command.Parameters.Clear();
        command.Parameters.AddWithValue("$id", 2);
        command.Parameters.AddWithValue("$name", "mail_relay_token");
        command.Parameters.AddWithValue("$value", "9d41c7e2ab384f0b6c5d");
        command.ExecuteNonQuery();
    }

    public static List<Dictionary<string, object?>> Search(string statement)
    {
        using var connection = new SqliteConnection(Source);
        connection.Open();
        using var command = connection.CreateCommand();
        command.CommandText = statement;
        using var reader = command.ExecuteReader();
        var rows = new List<Dictionary<string, object?>>();
        while (reader.Read())
        {
            var row = new Dictionary<string, object?>();
            for (var column = 0; column < reader.FieldCount; column++)
            {
                row[reader.GetName(column)] = reader.GetValue(column);
            }
            rows.Add(row);
        }
        return rows;
    }
}
