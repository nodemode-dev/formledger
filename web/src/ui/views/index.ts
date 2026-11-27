import type { ViewDef } from "../views";
import { views as docForms } from "./docform";
import { views as docLists } from "./doclists";
import { views as ledgerScreens } from "./ledger-screens";
import { views as masters } from "./masters";
import { views as payments } from "./payments";
import { views as statements } from "./statements";

export const ALL_VIEWS: ViewDef[] = [...docLists, ...docForms, ...payments, ...ledgerScreens, ...statements, ...masters];
