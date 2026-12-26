# Orkant: infrastructure as code

Run your [Orkant](https://orkant.com) projects from code: services, databases, buckets, domains, computers, environments and deployments. Clients for TypeScript, Python and Go, each able to do everything Orkant's [MCP server](https://orkant.com/docs/agent-tools) can.

## Install

**TypeScript** (Node 20.3 or newer)

```bash
npm install https://github.com/SmartAlfred/orkant_iac/releases/download/v0.7.0/orkant_iac-0.7.0.tgz
```

**Python** (3.10 or newer)

```bash
pip install https://github.com/SmartAlfred/orkant_iac/releases/download/v0.7.0/orkant_iac-0.7.0-py3-none-any.whl
```

With uv: `uv add` and the same address.

**Go** (1.24 or newer)

```bash
go get github.com/SmartAlfred/orkant_iac/go@v0.7.0
```

Then make a token in the dashboard under [Settings → Tokens](https://orkant.com/app/settings#tokens), and set it:

```bash
export ORKANT_TOKEN=sat_…
```

A token reads, or reads and deploys. Running commands and deleting are each allowed separately, and it can be kept to one project.

## Use

```ts
import { Orkant } from "orkant_iac";

const orkant = new Orkant();
const { organization } = await orkant.getToken();

const project = await orkant.createProject(organization!.id, { name: "shop" });
const web = await orkant.createService(project.id, { name: "web", image: "nginx:1.27", port: 80, public: true });
const live = await orkant.waitForDeployment(web.deployment!.id);
console.log(live.url);
```

```python
from orkant_iac import Orkant

orkant = Orkant()
organization = orkant.get_token()["organization"]

project = orkant.create_project(organization["id"], name="shop")
web = orkant.create_service(project["id"], name="web", image="nginx:1.27", port=80, public=True)
live = orkant.wait_for_deployment(web["deployment"]["id"])
print(live["url"])
```

```go
import orkant "github.com/SmartAlfred/orkant_iac/go"

client, err := orkant.New()
token, err := client.GetToken(ctx)

project, err := client.CreateProject(ctx, token.Organization.ID, orkant.CreateProjectRequest{Name: orkant.Set("shop")})
web, err := client.CreateService(ctx, project.ID, orkant.CreateServiceRequest{
	Name: "web", Image: orkant.Set("nginx:1.27"), Port: orkant.Set(80), Public: orkant.Set(true),
})
live, err := client.WaitForDeployment(ctx, web.Deployment.ID)
fmt.Println(*live.URL)
```

(Check each `err`: [`go/examples/`](go/examples) does.)

These are API calls, not a plan: running the above twice asks for two projects. [`examples/`](examples) (for Go, [`go/examples/`](go/examples)) has versions that look for what's already there first, so they can run again.

## Two ways to call

| | What it is | Answers |
| --- | --- | --- |
| `orkant.createService(…)`<br>`orkant.create_service(…)`<br>`client.CreateService(…)` | The [REST API](https://api.orkant.com/docs): a method for each of the 148 endpoints a token works on | Typed |
| `orkant.tools.createService(…)`<br>`orkant.tools.create_service(…)`<br>`client.Tools.CreateService(…)` | The [MCP server's tools](https://orkant.com/docs/agent-tools): all 113, with the same names and arguments | Arguments are typed, answers aren't |

Both use the same token. Prefer the REST methods for their types. Use `tools` for what only it has (sessions, notification channels, the error page, billing, putting back a deleted volume, …), and where its way is handier:

- **Variables.** `tools.set_variables` adds, changes and removes the ones you name, and deploys. The REST `setVariables` replaces the whole set and leaves it staged: a variable you leave out is removed.
- **Your code.** `tools.push_code` answers with a `command` that deploys the directory you run it in.
- **Connecting a database.** `tools.connect_database` takes `database_id` and `service_id`; the REST one has the database in its path, and calls both `service_id`.

In TypeScript, tools are in camelCase (`push_code` is `orkant.tools.pushCode`) and their fields stay as they are (`project_id`). In Python, a name that's a keyword gets an underscore (`from_`); `None` is sent as null, which clears a setting, and what you leave out isn't sent.

### In Go

- **What may be left out** is wrapped: `orkant.Set(80)` sends a value, `orkant.Null[int]()` sends null, which clears a setting, and a field you don't mention isn't sent. Required fields, lists and maps are plain.
- **Commands** (see [below](#start-commands)) are `orkant.CommandLine("npm start")` or `orkant.CommandArgs("npm", "start")`, and **`PrivateAccess`** is `orkant.AccessProject`, `orkant.AccessNone` or `orkant.AccessOnly("api", "group:workers")`.
- **In answers**, what can be missing is a pointer: `service.URL` is nil when there's none.
- **Tools** answer with an `orkant.Result`, JSON to read with `result.Decode(&yours)`.
- **Queries** are a pointer, `nil` for none: `client.ListCopies(ctx, id, &orkant.ListCopiesQuery{Limit: orkant.Set(20)})`.
- **Settings**: `orkant.New(orkant.WithToken(…), orkant.WithTimeout(…), orkant.WithMaxRetries(…), orkant.WithHTTPClient(…))`.

## Who can connect to what

Everything in a project can connect to everything else in it. `private_access` closes off a service, a database or a computer, when you make it or later:

```ts
await orkant.createDatabase(project.id, { engine: "postgres", private_access: ["api", "group:workers"] });
await orkant.updateService(worker.id, { private_access: "none" });
```

```python
orkant.create_database(project["id"], engine="postgres", private_access=["api", "group:workers"])
orkant.update_service(worker["id"], private_access="none")
```

```go
client.CreateDatabase(ctx, project.ID, orkant.CreateDatabaseRequest{Engine: "postgres", PrivateAccess: orkant.AccessOnly("api", "group:workers")})
client.UpdateService(ctx, worker.ID, orkant.UpdateServiceRequest{PrivateAccess: orkant.AccessNone})
```

- `"project"` is everything in the project (the default), `"none"` is nothing, and a list names services (by the name others reach them by) and groups (`group:` and the group's name). They have to be there already: make the services you name first.
- It's about connecting *to* it: a worker set to `"none"` still reaches your database. Its public address and open ports work as before.
- Changing it restarts nothing. For a database or a computer, `updateService` / `update_service` takes its id too.

[More about networking](https://orkant.com/docs/networking#who-can-connect-to-what)

## A container for each user

With `copies: "by_key"`, one service runs a separate container, a *copy*, for each key you choose, such as a user's id. Each has its own volume, sleeps when it isn't used, and can't reach the others.

```ts
const workspace = await orkant.createService(project.id, {
  name: "workspace", image: "nginx:1.27", port: 80, size: "xs",
  copies: "by_key", max_copies: 1000, max_awake: 50,
  volumes: [{ name: "home", mount_path: "/home/app" }],
});
await orkant.waitForDeployment(workspace.deployment!.id);
await orkant.putCopy(workspace.id, "anna"); // when Anna signs up; safe to repeat
```

```python
workspace = orkant.create_service(
    project["id"], name="workspace", image="nginx:1.27", port=80, size="xs",
    copies="by_key", max_copies=1000, max_awake=50,
    volumes=[{"name": "home", "mount_path": "/home/app"}],
)
orkant.wait_for_deployment(workspace["deployment"]["id"])
orkant.put_copy(workspace["id"], "anna")  # when Anna signs up; safe to repeat
```

```go
workspace, err := client.CreateService(ctx, project.ID, orkant.CreateServiceRequest{
	Name: "workspace", Image: orkant.Set("nginx:1.27"), Port: orkant.Set(80), Size: orkant.Set("xs"),
	Copies: orkant.Set("by_key"), MaxCopies: orkant.Set(1000), MaxAwake: orkant.Set(50),
	Volumes: []orkant.CreateServiceRequestVolumesItem{{Name: "home", MountPath: "/home/app"}},
})
_, err = client.WaitForDeployment(ctx, workspace.Deployment.ID)
_, err = client.PutCopy(ctx, workspace.ID, "anna", orkant.PutCopyRequest{}) // when Anna signs up; safe to repeat
```

Your backend, in the same project, then calls `http://workspace` with the header `Orkant-Copy: anna`. The first request starts the copy.

Go has the same methods as TypeScript, with a capital: `client.PutCopy(…)`, `client.AddCopyIP(…)`.

| TypeScript | Python | |
| --- | --- | --- |
| `putCopy(id, key)` | `put_copy(id, key)` | Makes the copy, or answers with the one there is. Nothing runs or is billed yet |
| `startCopy`, `stopCopy` | `start_copy`, `stop_copy` | Starts it before anyone visits; stops it and keeps its volume |
| `linkCopy(id, key, { path: "/" })` | `link_copy(id, key, path="/")` | For a service with `public: true`: a link that opens the copy in a browser |
| `listCopies`, `getCopy` | `list_copies`, `get_copy` | Their state, memory, disk and last error. Pages: pass `next_cursor` as `cursor` |
| `backUpCopy` | `back_up_copy` | Backs up its volume now, besides once a day |
| `addCopyIp`, `getCopyIp`, `deleteCopyIp` | `add_copy_ip`, `get_copy_ip`, `delete_copy_ip` | An IP address of its own: gives it one, says which, gives it back |
| `openCopyIpPort(id, key, { port: 25, allow: ["anywhere"] })` | `open_copy_ip_port(id, key, port=25, allow=["anywhere"])` | Opens a port on that address. `updateIpPort` and `closeIpPort` (`update_ip_port`, `close_ip_port`) change and close it |
| `deleteCopy` | `delete_copy` | **Deletes its volume and backups too, for good** |

- **Always on:** `putCopy(id, "anna", { always_on: true })` / `put_copy(id, "anna", always_on=True)` starts Anna's copy now and never lets it sleep. It's billed around the clock and takes one of the `max_awake` places. `false` lets it sleep again.
- `max_copies` and `max_awake` are required, and limit the bill. Both can be changed with `updateService` / `update_service`. A Hobby organization can have 10 copies of a service.
- **A dedicated IP** is for a copy that needs more than HTTP, such as a mail server for one customer. It's billed every month (`price_cents` in `getCopyIp`), needs a payment method, and keeps the copy always on, on the same server, while it has one. Every port is closed until you open it.
- `copies` can be turned on (`"by_key"`) or off (null) with `updateService` / `update_service`, but only before the service's first deploy.
- It's private unless you set `public: true`. Whoever has a copy's link gets in, so ask for one only once you know who the visitor is, and don't store it.
- `getLogs`, `searchServiceLogs` and `execInService` take `copy`, to look at or work in just one.

[`examples/workspaces.ts`](examples/workspaces.ts), [`examples/workspaces.py`](examples/workspaces.py) and [`go/examples/workspaces`](go/examples/workspaces/main.go) do all of it. [More about copies](https://orkant.com/docs/copies)

## Start commands

`command`, `entrypoint` and `release_command` take a line or a list:

```python
orkant.update_service(web["id"], command="npm run migrate && npm start -- --port $PORT")  # read as a shell reads it
orkant.update_service(web["id"], command=["npm", "start"])                                  # run exactly as it is
orkant.update_service(web["id"], command=None)                                              # the image's own again
```

In a line, `&&`, `|`, `>` and `$PORT` work, and the image needs `sh` for them. Use a list when they should stay plain text. In an image with an entrypoint, `command` is what the entrypoint gets as arguments: set `entrypoint` to run something else.

## Errors

Everything refused is an `OrkantError`, with a message that says what went wrong (and, for a refused request, with which field), a `code`, the HTTP `status` (none for a tool) and `details`. `waitForDeployment` / `wait_for_deployment` raises a `DeploymentFailedError` with the end of the log. In Go they are `*orkant.Error` and `*orkant.DeploymentFailedError`, found with `errors.As`, and `ctx` ends any call.

Reads are tried again after a lost connection or a gateway error. A change is only sent again after a 429, when it wasn't carried out, so nothing is made twice.

## Development

Methods and types are generated from [`spec/`](spec): the API's [OpenAPI document](https://api.orkant.com/openapi-token.json) and the MCP server's tool list. When Orkant has something new (the generator needs `gofmt`, which comes with Go):

```bash
ORKANT_TOKEN=sat_… node scripts/update-spec.mjs   # a token that may deploy: a read-only one isn't shown every tool
node scripts/generate.mjs
```

```bash
cd typescript && npm ci && npm test
cd python && uv run pytest && uv run pyright
cd go && go vet ./... && go test ./...
```

To release, set the version in `typescript/package.json`, `python/pyproject.toml` and the install commands above, and push a tag `v<version>`. CI adds the tag `go/v<version>`, which is the Go module's version.

MIT licensed.
