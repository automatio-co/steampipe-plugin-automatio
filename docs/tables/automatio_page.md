---
title: "Steampipe Table: automatio_page - Read web pages using SQL"
description: "Read the main content of a web page as Markdown with SQL."
---

# Table: automatio_page - Read web pages using SQL

Automatio reads a public web page and returns its main content as Markdown.

## Table Usage Guide

Each row is one page. A page that cannot be read still gives a row: `content` is null and `problem` says why.

**Important Notes**
- You must specify the `url` in the `where` or `join` clause to query this table.
- Each page is one paid call. Use a `limit` when you join many addresses.

## Examples

### Read one page

```sql+postgres
select
  title,
  content
from
  automatio_page
where
  url = 'https://example.com';
```

```sql+sqlite
select
  title,
  content
from
  automatio_page
where
  url = 'https://example.com';
```

### Read the first pages of a search

```sql+postgres
with found as (
  select
    rank,
    url
  from
    automatio_search
  where
    query = 'public libraries in Tallinn'
  order by
    rank
  limit 3
)
select
  found.rank,
  page.title,
  left(page.content, 200) as beginning
from
  found
  join automatio_page as page on page.url = found.url
order by
  found.rank;
```

```sql+sqlite
with found as (
  select
    rank,
    url
  from
    automatio_search
  where
    query = 'public libraries in Tallinn'
  order by
    rank
  limit 3
)
select
  found.rank,
  page.title,
  substr(page.content, 1, 200) as beginning
from
  found
  join automatio_page as page on page.url = found.url
order by
  found.rank;
```

### Check that a page still names something

```sql+postgres
select
  url,
  content ilike '%documentation%' as names_it
from
  automatio_page
where
  url = 'https://example.com';
```

```sql+sqlite
select
  url,
  content like '%documentation%' as names_it
from
  automatio_page
where
  url = 'https://example.com';
```

### List pages that could not be read

```sql+postgres
select
  url,
  problem
from
  automatio_page
where
  url in ('https://example.com', 'https://example.com/missing-page')
  and problem is not null;
```

```sql+sqlite
select
  url,
  problem
from
  automatio_page
where
  url in ('https://example.com', 'https://example.com/missing-page')
  and problem is not null;
```
