import os
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from routes import health_router, style_fit_router, xg_router
from routes.data_sources import router as data_sources_router

app = FastAPI(
    title="Tactical Intelligence Analytics API",
    description="ML-powered tactical analysis for professional football",
    version="1.0.0",
    docs_url="/docs",
    redoc_url="/redoc",
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

app.include_router(health_router)
app.include_router(style_fit_router)
app.include_router(xg_router)
app.include_router(data_sources_router)


if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
