import { drawAlternatives } from "@/layout/components/alternatives";
import {
  drawConsequences,
  drawGoals,
  drawScope,
} from "@/layout/components/cards";
import { drawDecision } from "@/layout/components/decision";
import type { SectionDrawer } from "@/layout/components/parts";
import { drawFindings, drawVerdict } from "@/layout/components/investigation";
import { drawPhases } from "@/layout/components/phases";
import { drawQuestions } from "@/layout/components/questions";
import { drawCriteria, drawRisks } from "@/layout/components/rfc";
import {
  drawChecklist,
  drawLastVerified,
  drawProcedures,
  drawScenarios,
} from "@/layout/components/runbook";

/**
 * The components the document view knows, by the model's component
 * name (DESIGN-0032 §4). A name with no entry is drawn as text.
 */
export const SECTION_DRAWERS: Readonly<Partial<Record<string, SectionDrawer>>> =
  {
    alternatives: drawAlternatives,
    cards: drawGoals,
    checklist: drawChecklist,
    consequences: drawConsequences,
    criteria: drawCriteria,
    decision: drawDecision,
    findings: drawFindings,
    "last-verified": drawLastVerified,
    phases: drawPhases,
    procedures: drawProcedures,
    questions: drawQuestions,
    risks: drawRisks,
    scenarios: drawScenarios,
    scope: drawScope,
    verdict: drawVerdict,
  };
