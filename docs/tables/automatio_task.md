---
title: "Steampipe Table: automatio_task - Query the tasks of your AI agent using SQL"
description: "See the tasks given to the Automatio agent through the API: state, result and credits spent."
---

# Table: automatio_task - Query the tasks of your AI agent using SQL

A task is a goal in plain words given to the Automatio agent through its API. The agent works on it and writes a result.

## Table Usage Guide

Each row is one task the API key can see. The table only reads: no query starts or changes a task.

**Important Notes**
- The API key needs agent runs switched on.
- A lower bound on `created_at` makes a query faster, because the newest tasks come first.
- The column `result` makes one more call for each task, so leave it out when you do not need it, or ask for one `id`.

## Examples

### List the latest tasks

```sql+postgres
select
  title,
  status,
  created_at
from
  automatio_task
order by
  created_at desc
limit 20;
```

```sql+sqlite
select
  title,
  status,
  created_at
from
  automatio_task
order by
  created_at desc
limit 20;
```

### Read the result of one task

```sql+postgres
select
  title,
  result
from
  automatio_task
where
  id = '1103fa2f-ce6b-5521-85d4-6fc6f06f8a3d';
```

```sql+sqlite
select
  title,
  result
from
  automatio_task
where
  id = '1103fa2f-ce6b-5521-85d4-6fc6f06f8a3d';
```

### See which tasks need you or failed

```sql+postgres
select
  id,
  title,
  status,
  updated_at
from
  automatio_task
where
  status in ('awaiting_input', 'failed');
```

```sql+sqlite
select
  id,
  title,
  status,
  updated_at
from
  automatio_task
where
  status in ('awaiting_input', 'failed');
```

### Add up the credits per day and model

```sql+postgres
select
  date_trunc('day', created_at) as day,
  model,
  count(*) as tasks,
  sum(credits_spent) as credits
from
  automatio_task
where
  created_at >= now() - interval '30 days'
group by
  day,
  model
order by
  day desc;
```

```sql+sqlite
select
  date(created_at) as day,
  model,
  count(*) as tasks,
  sum(credits_spent) as credits
from
  automatio_task
where
  created_at >= datetime('now', '-30 days')
group by
  day,
  model
order by
  day desc;
```
