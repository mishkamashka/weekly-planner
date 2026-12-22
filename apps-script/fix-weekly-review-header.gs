// Разовая починка шапки недельного ревью (Sheet1).
//
// В форме стало 8 вопросов mindset вместо 3, а шапка осталась старой, поэтому
// новые записи сдвинуты на 5 колонок относительно заголовков.
//
// Как запустить: Apps Script → Files → + → Script, вставить этот код, сохранить,
// выбрать функцию fixWeeklyReviewHeader и нажать Run. Деплой не нужен.
// Перед изменениями создаётся копия листа. Повторный запуск ничего не меняет.
// Использует SHEET_NAME и HEADERS из Code.gs.

// Записи до этой даты включительно сделаны по старой шапке.
const LAST_OLD_LAYOUT_DATE = "2026-07-12T17:04:44.473Z";
const OLD_MINDSET = ["take_space", "future_self", "doppelganger"]; // O, P, Q
const OLD_MINDSET_COL = 15;
const OLD_COLUMNS = 33;

function fixWeeklyReviewHeader() {
  const ss = SpreadsheetApp.getActiveSpreadsheet();
  const sheet = ss.getSheetByName(SHEET_NAME);
  const header = sheet.getRange(1, 1, 1, HEADERS.length).getValues()[0];

  if (HEADERS.every((h, i) => header[i] === h)) {
    console.log("Шапка уже правильная, ничего не меняю.");
    return;
  }
  const oldHeader = HEADERS.slice(0, OLD_MINDSET_COL - 1)
    .concat(OLD_MINDSET, HEADERS.slice(HEADERS.indexOf("self_20")));
  if (!oldHeader.every((h, i) => header[i] === h) || header.slice(OLD_COLUMNS).some(h => h !== "")) {
    throw new Error("Шапка не похожа ни на старую, ни на новую. Ничего не изменено.");
  }

  const backup = sheet.copyTo(ss).setName(SHEET_NAME + " backup " + new Date().toISOString().slice(0, 19).replace(/:/g, "-"));

  // Ячейки переносятся целиком, чтобы не потерять формат.
  const added = HEADERS.length - OLD_COLUMNS;
  let moved = 0;
  for (let row = 2; row <= sheet.getLastRow(); row++) {
    const value = sheet.getRange(row, 1).getValue();
    const date = value instanceof Date ? value.toISOString() : String(value);
    if (date === "" || date > LAST_OLD_LAYOUT_DATE) continue;

    sheet.getRange(row, OLD_MINDSET_COL + OLD_MINDSET.length, 1, added)
      .insertCells(SpreadsheetApp.Dimension.COLUMNS);
    // future_self остаётся в колонке P.
    sheet.getRange(row, OLD_MINDSET_COL).moveTo(sheet.getRange(row, HEADERS.indexOf("take_space") + 1));
    sheet.getRange(row, OLD_MINDSET_COL + 2).moveTo(sheet.getRange(row, HEADERS.indexOf("doppelganger") + 1));
    moved++;
  }

  sheet.getRange(1, 1, 1, HEADERS.length).setValues([HEADERS]).setFontWeight("bold");
  console.log("Готово. Перенесено старых записей: " + moved + ". Копия листа: " + backup.getName());
}
