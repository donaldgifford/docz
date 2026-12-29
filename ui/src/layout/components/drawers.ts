import { drawGoals, drawScope } from "@/layout/components/cards";
import type { SectionDrawer } from "@/layout/components/parts";
import { drawPhases } from "@/layout/components/phases";
import { drawQuestions } from "@/layout/components/questions";

/**
 * The components the document view knows, by the model's component
 * name (DESIGN-0032 §4). A name with no entry is drawn as text.
 */
export const SECTION_DRAWERS: Readonly<Partial<Record<string, SectionDrawer>>> =
  {
    cards: drawGoals,
    phases: drawPhases,
    questions: drawQuestions,
    scope: drawScope,
  };
