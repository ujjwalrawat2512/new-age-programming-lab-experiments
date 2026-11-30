from reportlab.lib import colors
from reportlab.lib.enums import TA_CENTER
from reportlab.lib.pagesizes import A4
from reportlab.lib.styles import ParagraphStyle, getSampleStyleSheet
from reportlab.lib.units import mm
from reportlab.platypus import Paragraph, Preformatted, SimpleDocTemplate, Spacer

PDF_PATH = r"d:\lab7\Exp26_Code_and_Output.pdf"
SOURCE_PATH = r"d:\lab7\Exp26.kt"

with open(SOURCE_PATH, "r", encoding="utf-8") as source_file:
    source = source_file.read()

output = """1. Default Parameters
Aarav | Role: Developer | Experience: 1 years
Meera | Role: Designer | Experience: 4 years

2. Named Arguments
Name: Rohan, Department: IT, Salary: 75000.0

3. Vararg Parameters
Vararg values: 10 20 30 40

4. Higher-Order Function
Original: [1, 2, 3, 4, 5]
Squares: [1, 4, 9, 16, 25]"""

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
    fontSize=8,
    leading=10.5,
    leftIndent=2 * mm,
    rightIndent=2 * mm,
    borderColor=colors.HexColor("#D1D5DB"),
    borderWidth=0.5,
    borderPadding=5,
    backColor=colors.HexColor("#F8FAFC"),
)

story = [
    Paragraph("Exp 26: Kotlin Function Declarations", title_style),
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
    title="Exp 26 Kotlin Function Declarations",
    author="Copilot",
)
doc.build(story)
print(PDF_PATH)
