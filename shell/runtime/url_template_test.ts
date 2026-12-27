import {
  buildRexUrl,
  buildFolderDrivenAppUrl,
  buildFolderDrivenWorkspaceUrl,
  parseRexUrl,
  replaceRexUrlParams,
} from "./url_template";

const appUrl = buildFolderDrivenAppUrl(
  "rex",
  "component-showcase",
  "data-forms.xaml",
  { modal: "form-modal", dir: "rtl", mode: "flexible" },
);

const workspaceUrl = buildFolderDrivenWorkspaceUrl(
  "rex",
  "finance",
  "records",
  ["voucher-904"],
  { view: "summary", diag: "LGC-REX-001" },
);

const appParsed = parseRexUrl(appUrl);
const workspaceParsed = parseRexUrl(workspaceUrl);
const updated = replaceRexUrlParams(appUrl, { modal: null, dir: "ltr", q: "رصيد" });

export const rexUrlTemplateTests = {
  appUrl,
  workspaceUrl,
  appParsed,
  workspaceParsed,
  updated,
  rejectedTraversal: parseRexUrl("/rex/finance/records/../voucher"),
  rejectedParamSegment: parseRexUrl("/rex/component-showcase/data-forms/modal/form-modal"),
};
