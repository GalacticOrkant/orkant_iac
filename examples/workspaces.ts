// A container of its own for each user: one service, and a copy of it per user id. Safe to run again.
// Run it with ORKANT_TOKEN set to a token that may deploy: ORKANT_USER is the user it opens a copy for.
import { Orkant } from "orkant_iac";

const user = process.env.ORKANT_USER ?? "anna";
const orkant = new Orkant();
const { organization } = await orkant.getToken();
if (!organization) throw new Error("This token has no organization");

const projects = (await orkant.listProjects(organization.id)).data;
const project = projects.find((p) => p.name === "workspaces") ?? (await orkant.createProject(organization.id, { name: "workspaces" }));

let workspace = (await orkant.getProject(project.id)).services.find((s) => s.name === "workspace");
if (!workspace) {
  const made = await orkant.createService(project.id, {
    name: "workspace",
    image: "nginx:1.27",
    port: 80,
    size: "xs",
    public: true, // each copy gets an address, which opens with a link
    copies: "by_key",
    max_copies: 10,
    max_awake: 5,
    volumes: [{ name: "home", mount_path: "/home/app" }],
  });
  if (made.deployment) await orkant.waitForDeployment(made.deployment.id);
  workspace = made;
}

await orkant.putCopy(workspace.id, user);
await orkant.startCopy(workspace.id, user);
// Only once you know who's asking: whoever has the link gets in.
console.log((await orkant.linkCopy(workspace.id, user, { path: "/" })).url);
