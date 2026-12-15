# Calculation rules

State of research 2026-10-22. Secondary sources only where marked; confirm with a tax adviser before production use.

## Values

| Year | Breakfast | Lunch / dinner | Tax-free top-up | Max per day (lunch) | Source |
|---|---|---|---|---|---|
| 2026 | €2.37 | €4.57 | €3.10 | €7.67 | 16. SvEV-Änderungsverordnung, BGBl. 29.12.2025 (€71 / €137 per month) |
| 2027 | €2.43 | €4.70 | €3.10 | €7.80 | 17. SvEV-Änderungsverordnung, BGBl. 2026 I Nr. 324, 29.10.2026 (€73 / €141 per month; secondary: NWB) |

Later years are added as rows; a missing year blocks the calculation of that year.

## Rules

| ID | Rule | Basis |
|---|---|---|
| R1 | One allowance per working day, for one meal: lunch, or breakfast or dinner when the meal choice is switched on and the day says so. | R 8.1 Abs. 7 Nr. 4 LStR; BMF 18.01.2019 |
| R2 | Allowance ≤ receipt total and ≤ benefit value + €3.10 (2026 breakfast: €5.47). | BMF 18.01.2019 |
| R3 | Food bought for eating right away or during the break counts (supermarket purchases included); extra items on a receipt do not harm when the meal part is identifiable. | BMF 18.01.2019; BayLfSt 13.05.2026 (secondary) |
| R4 | At most 15 allowances per month need no proof of working days; above 15 every day must be a provable working day. With proof chosen for a month, every meal day on a working day counts and no day limit applies: Monday to Friday except public holidays, minus days marked vacation, sick or off, plus weekends and holidays marked worked. The report includes the calendar. | R 8.1 Abs. 7 Nr. 4 LStR (secondary sources) |
| R5 | Homeoffice days and part-time days under 6 h qualify; a meal right after work counts. | BayLfSt 13.05.2026 (secondary) |
| R6 | Model A: allowance ≤ receipt total and ≤ benefit value + top-up; taxable part = min(allowance, benefit value), the rest tax-free. The company pays 25 % flat tax on the month's taxable sum, Soli 5.5 % and church tax on that tax (fractions of a cent dropped); no social security. | § 40 Abs. 2 Satz 1 Nr. 1 EStG; § 4 SolZG |
| R7 | Model B: parts as in R6, the taxable part taxed individually through payroll. | § 8 Abs. 2 EStG |
| R8 | Model C: allowance ≤ min(receipt total, top-up); the employee's own share (receipt − allowance) reduces the benefit value; taxable = min(allowance, benefit value − own share), taxed through payroll. Receipt ≥ benefit value + allowance → nothing taxable. | R 8.1 Abs. 7 Nr. 4 LStR |

"Benefit value" in R2 and R6–R8 is the value of the day's meal.

Days: the checked receipts of one date form one meal day (highest receipt by default, one explicitly selected receipt, or all of them when combined); above the day limit the days with the highest allowance count (without proven working days); ties go to the smaller taxable part, then the higher receipt total, then the earlier date. R4 limits how many days count, not which. Receipt selection changes only which receipt total is used; allowance caps, tax models and the day limit remain the same. Selecting one receipt, automatic selection and combining are mutually exclusive. Unchecking, deleting or moving the selected receipt to another date restores automatic selection for its old date. Closed reports retain their frozen choice and amounts.

## Sources

- [lohn-info.de: Sachbezug Verpflegung](https://lohn-info.de/sachbezug_verpflegung.html)
- [Haufe: Essenszuschuss](https://www.haufe.de/id/beitrag/essenszuschuss-HI521011.html)
- [IWW: Spielregeln für Essensgutscheine (BMF 18.01.2019)](https://www.iww.de/lgp/lohnsteuer/sachbezuege-die-neuen-spielregeln-fuer-die-nutzung-von-papiermaessigen-und-digitalen-essensgutscheinen-f119261)
- [IWW/WVV: Zuschuss zu Mahlzeiten](https://www.iww.de/wvv/steuergestaltung/lohnabrechnung-zuschuss-zu-mahlzeiten-und-essensmarken-die-neuen-spielregeln-kennen-und-umsetzen-f119716)
- [lohnsteuer-kompakt: Menüschecks 2026 (BayLfSt 13.05.2026)](https://redaktion.lohnsteuer-kompakt.de/menueschecks-und-essenszuschuesse-wichtige-fragen-fuer-2026/)
- [NWB: Sachbezugswerte 2027 (17. SvEV-Änderungsverordnung)](https://datenbank.nwb.de/Dokument/1103700/)
- [Haufe: Gestellung arbeitstäglicher Mahlzeiten](https://www.haufe.de/steuern/finanzverwaltung/gestellung-arbeitstaeglicher-mahlzeiten-durch-den-arbeitgeber_164_698648.html)

## To verify

Open questions are [GitHub issues labelled `question`](https://github.com/BlackDark/mahlzeit/issues?q=is%3Aissue+is%3Aopen+label%3Aquestion).
