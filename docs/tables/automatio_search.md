---
title: "Steampipe Table: automatio_search - Search the web using SQL"
description: "Search the web with SQL: the title, address and a short preview of each page found."
---

# Table: automatio_search - Search the web using SQL

Automatio's web search returns a ranked list of pages with a title, an address and a short preview.

## Table Usage Guide

Each row is one page found. Join the table with `automatio_page` to read the pages.

**Important Notes**
- You must specify the `query` in the `where` or `join` clause to query this table.
- `country` and `language` are optional and change which results come back.

## Examples

### Search the web

```sql+postgres
select
  rank,
  title,
  url
from
  automatio_search
where
  query = 'open data portals in the Baltic states'
order by
  rank;
```

```sql+sqlite
select
  rank,
  title,
  url
from
  automatio_search
where
  query = 'open data portals in the Baltic states'
order by
  rank;
```

### Get the results of one country

```sql+postgres
select
  title,
  url,
  description
from
  automatio_search
where
  query = 'heat pump subsidy 2027'
  and country = 'de'
  and language = 'de';
```

```sql+sqlite
select
  title,
  url,
  description
from
  automatio_search
where
  query = 'heat pump subsidy 2027'
  and country = 'de'
  and language = 'de';
```

### Compare several searches

```sql+postgres
select
  query,
  rank,
  title,
  url
from
  automatio_search
where
  query in ('steampipe postgres', 'steampipe sqlite')
  and rank <= 3
order by
  query,
  rank;
```

```sql+sqlite
select
  query,
  rank,
  title,
  url
from
  automatio_search
where
  query in ('steampipe postgres', 'steampipe sqlite')
  and rank <= 3
order by
  query,
  rank;
```

### Count which sites come up

```sql+postgres
select
  substring(url from '://([^/]+)') as site,
  count(*) as pages
from
  automatio_search
where
  query = 'opening hours public library Tallinn'
group by
  site
order by
  pages desc;
```

```sql+sqlite
select
  substr(url, 1, instr(substr(url, 9), '/') + 7) as site,
  count(*) as pages
from
  automatio_search
where
  query = 'opening hours public library Tallinn'
group by
  site
order by
  pages desc;
```
