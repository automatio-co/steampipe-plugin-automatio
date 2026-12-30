# Automatio Plugin for Steampipe

Use SQL to search the web, read pages and query the tasks of your [Automatio](https://automatio.ai) agent.

- **[Get started →](https://hub.steampipe.io/plugins/automatio-co/automatio)**
- Documentation: [Table definitions & examples](https://github.com/automatio-co/steampipe-plugin-automatio/tree/main/docs/tables)
- Community: [Join #steampipe on Slack →](https://turbot.com/community/join)
- Get involved: [Issues](https://github.com/automatio-co/steampipe-plugin-automatio/issues)

## Quick start

Until the plugin is on the Steampipe Hub, build it from this repository with [Go](https://go.dev) and `make`, then copy `config/automatio.spc` to `~/.steampipe/config`.

Make an API key at [automatio.ai/integrations](https://automatio.ai/integrations?tab=api-keys) and set it:

```sh
export AUTOMATIO_API_KEY=aut_0123456789abcdef0123456789abcdef
```

Run a query:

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

| Table | What it holds |
|---|---|
| [automatio_search](docs/tables/automatio_search.md) | Pages found by a web search |
| [automatio_page](docs/tables/automatio_page.md) | The main content of a web page as Markdown |
| [automatio_task](docs/tables/automatio_task.md) | Tasks given to the agent through the API, and their results |

A search and a read page spend credits of the key's owner. No table starts a task.

## Developing

```sh
git clone https://github.com/automatio-co/steampipe-plugin-automatio.git
cd steampipe-plugin-automatio
go test ./...
make
```

## License

[Apache License 2.0](LICENSE). Questions: support@automatio.ai
