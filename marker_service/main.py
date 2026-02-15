from fastapi import FastAPI, UploadFile, File, HTTPException
import uvicorn
import os
import shutil
import uuid
import subprocess
import json
import tempfile

app = FastAPI(title="Marker Service", description="PDF to Markdown conversion service")

@app.get("/")
async def root():
    return {"message": "Marker Service is running", "version": "1.0"}

@app.post("/convert")
async def convert_pdf(file: UploadFile = File(...)):
    if not file.filename.lower().endswith(".pdf"):
        raise HTTPException(status_code=400, detail="Only PDF files are supported")
    
    # 创建临时文件
    with tempfile.NamedTemporaryFile(suffix='.pdf', delete=False) as temp_pdf:
        temp_pdf.write(await file.read())
        temp_pdf_path = temp_pdf.name
    
    try:
        # 使用系统命令调用marker_single
        result = subprocess.run([
            'marker_single', 
            temp_pdf_path,
            '--output_format', 'markdown',
            '--force_ocr'
        ], capture_output=True, text=True, timeout=300)
        
        if result.returncode != 0:
            raise Exception(f"Marker conversion failed: {result.stderr}")
        
        # 读取输出文件
        output_file = temp_pdf_path.replace('.pdf', '.md')
        if os.path.exists(output_file):
            with open(output_file, 'r', encoding='utf-8') as f:
                markdown_content = f.read()
            # 清理输出文件
            os.remove(output_file)
            return {"markdown": markdown_content}
        else:
            raise Exception("Output file not generated")
            
    except subprocess.TimeoutExpired:
        raise HTTPException(status_code=500, detail="PDF conversion timed out")
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
    finally:
        # 清理临时文件
        if os.path.exists(temp_pdf_path):
            os.remove(temp_pdf_path)


if __name__ == "__main__":
    # 检查marker_single命令是否存在
    if not shutil.which('marker_single'):
        print("Error: marker_single command not found. Please install marker-pdf:")
        print("pip install marker-pdf")
        exit(1)
    
    uvicorn.run(app, host="0.0.0.0", port=8001)
