// A project with a web service and a Postgres. Safe to run again: it uses what's already there.
// Run it with ORKANT_TOKEN set to a token that may deploy.
import { Orkant } from "orkant_iac";

const orkant = new Orkant();
const { organization } = await orkant.getToken();
if (!organization) throw new Error("This token has no organization");

const projects = (await orkant.listProjects(organization.id)).data;
const project = projects.find((p) => p.name === "shop") ?? (await orkant.createProject(organization.id, { name: "shop" }));

const { services } = await orkant.getProject(project.id);
let web = services.find((s) => s.name === "web");
if (!web) {
  const made = await orkant.createService(project.id, { name: "web", image: "nginx:1.27", port: 80, public: true });
  if (made.deployment) await orkant.waitForDeployment(made.deployment.id);
  web = made;
}
if (!services.some((s) => s.name === "postgres")) {
  const db = await orkant.createDatabase(project.id, { engine: "postgres", name: "postgres" });
  await orkant.tools.connectDatabase({ database_id: db.id, service_id: web.id });
}
console.log((await orkant.getService(web.id)).url);
