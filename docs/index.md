---
organization: automatio-co
category: ["ai"]
brand_color: "#111111"
display_name: "Automatio"
short_name: "automatio"
description: "Steampipe plugin to search the web, read pages and query your agent's tasks with Automatio."
og_description: "Query Automatio with SQL! Open source CLI. No DB required."
og_image: "/images/plugins/automatio-co/automatio-social-graphic.png"
icon_url: "/images/plugins/automatio-co/automatio.svg"
---

# Automatio + Steampipe

[Automatio](https://automatio.ai) is an AI agent for automation, coding and research. Its API also searches the web and reads pages.

[Steampipe](https://steampipe.io) is an open source zero-ETL engine to instantly query cloud APIs using SQL.

For example:

```sql
select
  rank,
  title,
  url
from
  automatio_search
where
  query = 'public libraries in Tallinn'
  and country = 'ee'
  and rank <= 3
order by
  rank;
```

```
+------+-------------------------+-----------------------------------------------------+
| rank | title                   | url                                                 |
+------+-------------------------+-----------------------------------------------------+
| 1    | Tallinn Libraries       | https://www.tallinn.ee/en/kultuur/tallinn-libraries |
| 2    | Tallinn Libraries       | https://tallinnaraamatukogud.ee/en/                 |
| 3    | Tallinn Central Library | https://keskraamatukogu.ee/en/                      |
+------+-------------------------+-----------------------------------------------------+
```

## Documentation

- **[Table definitions & examples →](/plugins/automatio-co/automatio/tables)**

## Get started

### Install

Download and install the latest Automatio plugin:

```sh
steampipe plugin install automatio-co/automatio
```

### Credentials

| Item | Description |
|---|---|
| Credentials | Automatio requires an [API key](https://automatio.ai/integrations?tab=api-keys). An account starts free with 1,000 credits and no card. |
| Permissions | The key's owner chooses what a key may do. `automatio_task` needs a key with agent runs switched on. |
| Radius | Each connection represents one Automatio API key. |
| Resolution | 1. The key set in the config file (`~/.steampipe/config/automatio.spc`)<br />2. The key in the environment variable `AUTOMATIO_API_KEY`. |

### Configuration

Installing the latest Automatio plugin will create a config file (`~/.steampipe/config/automatio.spc`) with a single connection named `automatio`:

```hcl
connection "automatio" {
  plugin = "automatio-co/automatio"

  # Your API key. Make one at https://automatio.ai/integrations?tab=api-keys
  # The table automatio_task needs a key that has agent runs switched on.
  # This can also be set via the AUTOMATIO_API_KEY environment variable.
  # api_key = "aut_0123456789abcdef0123456789abcdef"
}
```

### What a query costs

A search and a read page spend credits of the key's owner, one call for each search and each page. A join of `automatio_search` with `automatio_page` reads every page it joins, so use a `limit`. Steampipe keeps results in its cache for 5 minutes by default, and a repeated query in that time spends nothing. Listing tasks is free. Prices are in the [API documentation](https://automatio.ai/api-docs).

No table starts a task of the agent.

### How fast a query runs

The API allows 60 calls a minute for a key. The plugin makes 5 calls at once and then stays under that limit, so a query over 100 pages takes about 2 minutes. When the API still asks to wait, the plugin waits and tries the call up to 3 more times.

## Get involved

- Open source: https://github.com/automatio-co/steampipe-plugin-automatio
- Community: [Join #steampipe on Slack →](https://turbot.com/community/join)
