import type { ViewDef } from "../views";
import { views as dashboards } from "./dashboards";
import { views as docForms } from "./docform";
import { views as docLists } from "./doclists";
import { views as fiscal } from "./fiscal";
import { views as ledgerScreens } from "./ledger-screens";
import { views as masters } from "./masters";
import { views as payments } from "./payments";
import { views as statements } from "./statements";
import { views as templates } from "./templates";

export const ALL_VIEWS: ViewDef[] = [...dashboards, ...docLists, ...docForms, ...payments, ...ledgerScreens, ...statements, ...masters, ...fiscal, ...templates];
