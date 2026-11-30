from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.pdfbase import pdfmetrics
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.pdfgen import canvas
from reportlab.platypus import Paragraph, Preformatted, SimpleDocTemplate, Spacer

PDF_PATH = r"d:\lab7\Exp13_Code_and_Output.pdf"
SOURCE_PATH = r"d:\lab7\Exp13.fsx"

with open(SOURCE_PATH, "r", encoding="utf-8") as source_file:
    source = source_file.read()

output = """Starting three asynchronous tasks...
[21:24:30.3045351] Task 3: started (delay 500 ms)
[21:24:30.3045463] Task 1: started (delay 700 ms)
[21:24:30.3045255] Task 2: started (delay 300 ms)
[21:24:30.6311683] Task 2: finished
[21:24:30.8110770] Task 3: finished
[21:24:31.0142180] Task 1: finished

All tasks completed. Collected results:
Task 1 => Downloaded user profiles
Task 2 => Generated report
Task 3 => Processed image batch"""

styles = getSampleStyleSheet()
title_style = ParagraphStyle(
    "TitleCustom",
    parent=styles["Title"],
    alignment=TA_CENTER,
    fontName="Helvetica-Bold",
    fontSize=16,
    leading=20,
    textColor=colors.HexColor("#1F2937"),
)
heading_style = ParagraphStyle(
    "HeadingCustom",
    parent=styles["Heading2"],
    fontName="Helvetica-Bold",
    fontSize=12,
    leading=15,
    textColor=colors.HexColor("#1F2937"),
)
code_style = ParagraphStyle(
    "CodeCustom",
    parent=styles["Code"],
    fontName="Courier",
    fontSize=8.5,
    leading=11,
    leftIndent=2 * mm,
    rightIndent=2 * mm,
    borderColor=colors.HexColor("#D1D5DB"),
    borderWidth=0.5,
    borderPadding=5,
    backColor=colors.HexColor("#F8FAFC"),
)

story = [
    Paragraph("Exp 13: Asynchronous and Parallel Workflows in F#", title_style),
    Spacer(1, 5 * mm),
    Paragraph("Source Code", heading_style),
    Spacer(1, 2 * mm),
    Preformatted(source, code_style),
    Spacer(1, 5 * mm),
    Paragraph("Program Output", heading_style),
    Spacer(1, 2 * mm),
    Preformatted(output, code_style),
]

doc = SimpleDocTemplate(
    PDF_PATH,
    pagesize=A4,
    rightMargin=15 * mm,
    leftMargin=15 * mm,
    topMargin=15 * mm,
    bottomMargin=15 * mm,
    title="Exp 13 F# Asynchronous Workflows",
    author="Copilot",
)
doc.build(story)
print(PDF_PATH)
