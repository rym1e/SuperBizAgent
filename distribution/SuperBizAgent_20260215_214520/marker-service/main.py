import uvicorn
from fastapi import FastAPI, File, UploadFile
from fastapi.responses import JSONResponse
import tempfile
import os

app = FastAPI(title="SuperBizAgent PDF Converter")

@app.get("/")
async def root():
    return {"message": "SuperBizAgent PDF Converter", "status": "running"}

@app.get("/health")
async def health():
    return {"status": "healthy", "service": "pdf-converter"}

@app.post("/convert")
async def convert_pdf(file: UploadFile = File(...)):
    """简单的PDF转文本服务"""
    try:
        # 保存上传的文件
        with tempfile.NamedTemporaryFile(delete=False, suffix='.pdf') as tmp_file:
            content = await file.read()
            tmp_file.write(content)
            tmp_path = tmp_file.name
        
        # 简单的文本提取（实际项目中这里会使用真正的PDF解析）
        result = f"# {file.filename}\n\n这是一个PDF文件的简单转换结果。\n文件大小: {len(content)} 字节"
        
        # 清理临时文件
        os.unlink(tmp_path)
        
        return JSONResponse({
            "success": True,
            "content": result,
            "filename": file.filename
        })
        
    except Exception as e:
        return JSONResponse({
            "success": False,
            "error": str(e)
        }, status_code=500)

if __name__ == "__main__":
    print("Starting SuperBizAgent PDF Converter...")
    uvicorn.run(app, host="0.0.0.0", port=8002)
