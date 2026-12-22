// Weekly check-ins — Google Apps Script
// Копия скрипта из таблицы "weekly check-ins" (Extensions → Apps Script).
// Принимает записи формы weekly review и энергию от бота weekly-planner.
//
// Токен для энергии: Project Settings → Script Properties → ENERGY_TOKEN.
// После правок: Deploy → Manage deployments → Edit → New version → Deploy.
// Не создавай New deployment: у него будет другой URL.

const SHEET_NAME = "Sheet1";

const HEADERS = [
  "date","week_color","week_word","week_good","week_hard",
  // habits
  "flowers","portuguese","snacks","stretch","morning","climb_journal","ai_hour","shower","foot_rehab",
  // mindset (все 8 — незаполненные будут пустыми)
  "doppelganger","future_self","not_a_problem","judgement_gap","greet_thoughts","allow_sadness","take_space","enjoy_moment",
  // self
  "self_20","self_10",
  // climbing
  "climb_goal","climb_rehab","climb_strength","climb_surprising","climb_mental","climb_fun",
  "climb_good","climb_hard","climb_mantra",
  // forward
  "next_color","next_plans","next_future","next_care","next_mantra",
];

const ENERGY_SHEET_NAME = "energy check-in";
const ENERGY_DAYS = ["mon","tue","wed","thu","fri","sat","sun"];
const ENERGY_MENTAL_COL = 2;    // B–H
const ENERGY_PHYSICAL_COL = 10; // J–P
const ENERGY_LEGEND_COL = 18;   // R
const ENERGY_HEADER_ROWS = 2;
const ENERGY_RATINGS = {
  super_tired: { label: "Super Tired", color: "#ff0000" },
  tired:       { label: "Tired",       color: "#ff9900" },
  a_bit_tired: { label: "A Bit Tired", color: "#ffff00" },
  rested:      { label: "Rested",      color: "#00ff00" },
  great:       { label: "Great",       color: "#00ffff" },
};

function getSheet() {
  const ss = SpreadsheetApp.getActiveSpreadsheet();
  let sheet = ss.getSheetByName(SHEET_NAME);
  if (!sheet) sheet = ss.insertSheet(SHEET_NAME);
  // Ensure header row exists
  if (sheet.getLastRow() === 0) {
    sheet.appendRow(HEADERS);
    sheet.getRange(1, 1, 1, HEADERS.length).setFontWeight("bold");
  }
  return sheet;
}

function getEnergySheet() {
  const ss = SpreadsheetApp.getActiveSpreadsheet();
  let sheet = ss.getSheetByName(ENERGY_SHEET_NAME);
  if (!sheet) sheet = ss.insertSheet(ENERGY_SHEET_NAME);
  if (sheet.getLastRow() === 0) {
    sheet.getRange(1, ENERGY_MENTAL_COL).setValue("mental").setFontWeight("bold");
    sheet.getRange(1, ENERGY_PHYSICAL_COL).setValue("physical").setFontWeight("bold");
    sheet.getRange(2, ENERGY_MENTAL_COL, 1, 7).setValues([ENERGY_DAYS]);
    sheet.getRange(2, ENERGY_PHYSICAL_COL, 1, 7).setValues([ENERGY_DAYS]);
    Object.values(ENERGY_RATINGS).forEach((r, i) => {
      sheet.getRange(1 + i, ENERGY_LEGEND_COL).setValue(r.label).setBackground(r.color);
    });
  }
  return sheet;
}

// Закрашивает день в блоках mental и physical. Повторная запись перекрашивает.
function saveEnergy(data) {
  const token = PropertiesService.getScriptProperties().getProperty("ENERGY_TOKEN");
  if (!token || data.token !== token) throw new Error("bad token");

  const mental = ENERGY_RATINGS[data.mental];
  const physical = ENERGY_RATINGS[data.physical];
  if (!mental || !physical) throw new Error("unknown rating");
  if (!data.week || !Number.isInteger(data.day) || data.day < 0 || data.day > 6) {
    throw new Error("bad week or day");
  }

  const lock = LockService.getScriptLock();
  lock.waitLock(10000);
  try {
    const sheet = getEnergySheet();
    const labels = sheet.getRange(1, 1, sheet.getLastRow(), 1).getDisplayValues().map(r => r[0]);
    let row = labels.indexOf(data.week) + 1;
    if (row === 0) {
      // Последняя подпись в колонке A: легенда справа не должна сдвигать недели.
      let last = labels.length;
      while (last > ENERGY_HEADER_ROWS && labels[last - 1] === "") last--;
      row = Math.max(last, ENERGY_HEADER_ROWS) + 1;
      // Формат "текст", чтобы Google не превратил подпись в дату.
      sheet.getRange(row, 1).setNumberFormat("@").setValue(data.week);
    }
    sheet.getRange(row, ENERGY_MENTAL_COL + data.day).setBackground(mental.color);
    sheet.getRange(row, ENERGY_PHYSICAL_COL + data.day).setBackground(physical.color);
    SpreadsheetApp.flush();
  } finally {
    lock.releaseLock();
  }
}

// POST — save a new entry
function doPost(e) {
  try {
    const data = JSON.parse(e.postData.contents);

    if (data.type === "energy") {
      saveEnergy(data);
      return ContentService
        .createTextOutput(JSON.stringify({ ok: true }))
        .setMimeType(ContentService.MimeType.JSON);
    }

    const sheet = getSheet();

    const row = HEADERS.map(key => {
      // habits and mindset are nested objects
      if (["flowers","portuguese","snacks","stretch","morning","climb_journal","ai_hour","shower","foot_rehab"].includes(key)) {
        return data.habits?.[key] ?? "";
      }
      if (["doppelganger","future_self","not_a_problem","judgement_gap","greet_thoughts","allow_sadness","take_space","enjoy_moment"].includes(key)) {
        return data.mindset?.[key] ?? "";
      }
      return data[key] ?? "";
    });

    sheet.appendRow(row);

    return ContentService
      .createTextOutput(JSON.stringify({ ok: true }))
      .setMimeType(ContentService.MimeType.JSON);
  } catch(err) {
    return ContentService
      .createTextOutput(JSON.stringify({ ok: false, error: err.message }))
      .setMimeType(ContentService.MimeType.JSON);
  }
}

// GET — read all entries as JSON
function doGet(e) {
  try {
    const sheet = getSheet();
    const rows = sheet.getDataRange().getValues();
    if (rows.length <= 1) {
      return ContentService
        .createTextOutput(JSON.stringify({ rows: [] }))
        .setMimeType(ContentService.MimeType.JSON);
    }

    const headers = rows[0];
    const entries = rows.slice(1).map(row => {
      const entry = {};
      const habits = {};
      const mindset = {};
      const habitKeys = ["flowers","portuguese","snacks","stretch","morning","climb_journal","ai_hour","shower","foot_rehab"];
      const mindsetKeys = ["doppelganger","future_self","not_a_problem","judgement_gap","greet_thoughts","allow_sadness","take_space","enjoy_moment"];

      headers.forEach((h, i) => {
        if (habitKeys.includes(h)) habits[h] = row[i];
        else if (mindsetKeys.includes(h)) mindset[h] = row[i];
        else entry[h] = row[i];
      });

      entry.habits = habits;
      entry.mindset = mindset;
      return entry;
    });

    // newest first
    entries.reverse();

    return ContentService
      .createTextOutput(JSON.stringify({ rows: entries }))
      .setMimeType(ContentService.MimeType.JSON);
  } catch(err) {
    return ContentService
      .createTextOutput(JSON.stringify({ rows: [], error: err.message }))
      .setMimeType(ContentService.MimeType.JSON);
  }
}
