---
title: SQL
description: Parse and highlight SQL in Go with transit, with grammars for PostgreSQL, MySQL, SQLite, Oracle, SQL Server, DuckDB, ClickHouse, Trino and CQL, and code inside SQL strings.
sidebar:
  order: 3
---

transit has a grammar for each of these dialects of SQL. xo writes most of them
in the repository of transit, from the reference manual of each database:

| Dialect | Package |
| --- | --- |
| PostgreSQL | `github.com/xo/transit/grammars/postgres/postgres` |
| PL/pgSQL | `github.com/xo/transit/grammars/postgres/plpgsql` |
| MySQL and MariaDB | `github.com/xo/transit/grammars/mysql` |
| SQLite | `github.com/xo/transit/grammars/sqlite3` |
| Oracle, SQL and PL/SQL | `github.com/xo/transit/grammars/oracle` |
| SQL Server | `github.com/xo/transit/grammars/sqlserver` |
| DuckDB | `github.com/xo/transit/grammars/duckdb` |
| ClickHouse | `github.com/xo/transit/grammars/clickhouse` |
| Trino, Presto and Athena | `github.com/xo/transit/grammars/trino` |
| Cassandra and ScyllaDB (CQL) | `github.com/xo/transit/grammars/cql` |
| Snowflake, BigQuery, Databricks and others | `github.com/xo/transit/grammars/sql` |
| the input of usql, for every dialect | `github.com/xo/transit/grammars/usql` |

[Languages](/guides/languages/) shows the code sample of each one.

## Code inside SQL

A SQL grammar of xo gives the code in a string to the grammar of its language:

| Grammar | The code that it injects |
| --- | --- |
| `postgres` | the body of a function or of `DO` in PL/pgSQL, SQL, PL/Python, PL/v8 and PL/sh |
| `sql` | the body of a function with `LANGUAGE PYTHON`, `JAVASCRIPT`, `JAVA` or `SQL`, and the SQL of `EXECUTE IMMEDIATE` |
| `trino` | the body of a function with `LANGUAGE PYTHON` |
| `oracle` | the SQL of `EXECUTE IMMEDIATE`, also in a q-string |
| `sqlserver` | the SQL of `EXEC('...')` and of `sp_executesql`, and the Python script of `sp_execute_external_script` |
| `mysql` | the SQL of `PREPARE ... FROM` |

::cast[PL/pgSQL, PL/Python and DO, each colored with its grammar]{name="injections"}

A string of SQL is one token with its quotes. Pass `inject.WithOffset()` to
`Layers`, so that a layer parses the text without its quotes. [Injections](/tutorials/injections/)
gives a complete program.

## Statements and dialects

The usql grammar splits a script into statements, and its options follow the
rules of a dialect, such as the comments and the quotes. [Split SQL by
dialect](/tutorials/dialects/) gives a complete program. [Complete at a
cursor](/tutorials/complete/) lists what can come at a cursor, which usql uses
to complete SQL.

## Highlight SQL from the command line

```sh
transit -l postgres functions.sql
transit -l mysql -s github dump.sql
```

The extension `.sql` gives the generic grammar `sql`. Name the dialect with
`-l`, or use its extension, such as `.pgsql` or `.tsql`.
