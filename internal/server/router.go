package server

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	goi18n "github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go_backend/internal/db"
	"go_backend/internal/locale"
	"go_backend/internal/models"
)

// generateAuthToken returns a cryptographically secure random token encoded as hex.
func generateAuthToken() (string, error) {
	b := make([]byte, 32) // 256-bit token
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type resolvedInstitute struct {
	ID   uint
	Name string
	Host string
}

func resolveTenantHost(c *gin.Context) string {
	// Prefer explicit tenant header from frontend so we don't rely on query params.
	host := strings.TrimSpace(c.GetHeader("X-Institute-Host"))

	// Fallback to Origin header (parse as URL) if custom header is missing.
	if host == "" {
		if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
			if u, err := url.Parse(origin); err == nil && u.Host != "" {
				host = u.Host
			}
		}
	}

	// Final fallback: use the actual HTTP Host header.
	if host == "" {
		host = c.Request.Host
	}

	host = strings.ToLower(strings.TrimSpace(host))
	// Strip port if present: "example.com:5173" -> "example.com".
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}
	return host
}

func resolveInstituteByHost(c *gin.Context) (*models.Institiue, bool) {
	host := resolveTenantHost(c)
	if host == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "host is required"})
		return nil, false
	}
	if db.DB == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database not initialized"})
		return nil, false
	}

	var inst models.Institiue
	if err := db.DB.Where("LOWER(host) = ?", host).First(&inst).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "institute not found for host",
				"host":  host,
			})
			return nil, false
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to query institute"})
		return nil, false
	}
	return &inst, true
}

func loadRoleByID(roleID uint) (*models.Role, bool) {
	if db.DB == nil {
		return nil, false
	}
	var role models.Role
	if err := db.DB.Where("id = ?", roleID).First(&role).Error; err != nil {
		return nil, false
	}
	return &role, true
}

// requireSuperadmin extracts the bearer token, validates it against the users
// table and ensures the user has the "superadmin" role. It writes an
// appropriate JSON error response and returns (nil, false) on failure.
func requireSuperadmin(c *gin.Context) (*models.User, bool) {
	authz := strings.TrimSpace(c.GetHeader("Authorization"))
	if authz == "" || !strings.HasPrefix(strings.ToLower(authz), "bearer ") {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "missing or invalid Authorization header",
		})
		return nil, false
	}
	token := strings.TrimSpace(authz[7:])
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "missing bearer token",
		})
		return nil, false
	}

	if db.DB == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "database not initialized",
		})
		return nil, false
	}

	// Look up superadmin role.
	var role models.Role
	if err := db.DB.Where("name = ?", "superadmin").First(&role).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   "superadmin role not configured",
		})
		return nil, false
	}

	var user models.User
	if err := db.DB.Where("role_id = ? AND auth_token = ?", role.ID, token).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "invalid or expired token",
			})
			return nil, false
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "failed to validate token",
		})
		return nil, false
	}

	return &user, true
}

// NewRouter constructs the Gin engine with common middleware and routes.
func NewRouter(bundle *goi18n.Bundle) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), locale.Middleware(bundle))

	// Very permissive CORS for development – allows all origins and common headers/methods.
	// TODO: tighten this for production.
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Institute-Host")

		// Handle preflight quickly.
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// In-memory HTML template for the root page.
	tmpl := template.Must(template.New("index.html").Parse(`
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <title>Go Backend Status</title>
  <style>
    :root {
      --bg: #0f172a;
      --card: #020617;
      --accent: #22c55e;
      --accent-soft: rgba(34, 197, 94, 0.12);
      --text: #e5e7eb;
      --muted: #9ca3af;
      --danger: #f97373;
      --danger-soft: rgba(248, 113, 113, 0.12);
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      background: radial-gradient(circle at top, #1e293b, #020617);
      color: var(--text);
    }
    .card {
      width: 100%;
      max-width: 720px;
      background: linear-gradient(135deg, rgba(148, 163, 184, 0.16), transparent);
      border-radius: 24px;
      padding: 1px;
      box-shadow: 0 24px 60px rgba(15, 23, 42, 0.8);
    }
    .card-inner {
      background: radial-gradient(circle at top left, rgba(34,197,94,0.08), var(--card));
      border-radius: 22px;
      padding: 28px 32px;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 4px 10px;
      border-radius: 999px;
      font-size: 11px;
      text-transform: uppercase;
      letter-spacing: 0.12em;
      background: rgba(15, 118, 110, 0.16);
      color: #99f6e4;
    }
    .badge-dot {
      width: 8px;
      height: 8px;
      border-radius: 999px;
      background: #22c55e;
      box-shadow: 0 0 0 6px rgba(34, 197, 94, 0.35);
    }
    .title {
      font-size: 26px;
      margin-top: 18px;
      margin-bottom: 8px;
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .title-accent {
      width: 26px;
      height: 26px;
      border-radius: 8px;
      background: radial-gradient(circle at 30% 0, #bbf7d0, #22c55e);
      box-shadow: 0 10px 25px rgba(34, 197, 94, 0.7);
      display: flex;
      align-items: center;
      justify-content: center;
      color: #022c22;
      font-weight: 700;
      font-size: 16px;
    }
    .subtitle {
      font-size: 14px;
      color: var(--muted);
      max-width: 480px;
    }
    .grid {
      display: grid;
      grid-template-columns: minmax(0, 1.6fr) minmax(0, 1.2fr);
      gap: 20px;
      margin-top: 26px;
    }
    @media (max-width: 720px) {
      .card-inner { padding: 22px 18px; }
      .grid { grid-template-columns: minmax(0, 1fr); }
    }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 6px 12px;
      border-radius: 999px;
      background: rgba(15, 23, 42, 0.8);
      font-size: 11px;
    }
    .pill small {
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.14em;
      color: var(--muted);
    }
    .code {
      font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace;
      font-size: 12px;
      padding: 10px 12px;
      border-radius: 12px;
      background: rgba(15, 23, 42, 0.9);
      border: 1px solid rgba(148, 163, 184, 0.35);
      color: #e5e7eb;
      word-break: break-all;
    }
    .muted-label {
      font-size: 11px;
      text-transform: uppercase;
      letter-spacing: 0.16em;
      color: var(--muted);
      margin-bottom: 6px;
    }
    .button {
      position: relative;
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 8px;
      padding: 9px 16px;
      border-radius: 999px;
      border: none;
      cursor: pointer;
      background: radial-gradient(circle at 20% 0, #bbf7d0, #22c55e);
      color: #022c22;
      font-weight: 600;
      font-size: 13px;
      box-shadow: 0 12px 35px rgba(34, 197, 94, 0.65);
      transition: transform 0.12s ease, box-shadow 0.12s ease, filter 0.12s ease;
    }
    .button:hover {
      transform: translateY(-1px);
      box-shadow: 0 18px 40px rgba(34, 197, 94, 0.75);
      filter: brightness(1.05);
    }
    .button:active {
      transform: translateY(0);
      box-shadow: 0 8px 20px rgba(34, 197, 94, 0.6);
      filter: brightness(0.98);
    }
    .button-icon {
      width: 18px;
      height: 18px;
      border-radius: 999px;
      background: rgba(6, 95, 70, 0.18);
      display: flex;
      align-items: center;
      justify-content: center;
      font-size: 12px;
    }
    .status-chip {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 10px;
      border-radius: 999px;
      font-size: 11px;
      background: var(--accent-soft);
      color: #bbf7d0;
    }
    .status-chip--danger {
      background: var(--danger-soft);
      color: #fecaca;
    }
    .status-dot {
      width: 7px;
      height: 7px;
      border-radius: 999px;
      background: var(--accent);
    }
    .status-dot--danger {
      background: var(--danger);
    }
    .status-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
      margin-top: 12px;
    }
    .status-card {
      border-radius: 14px;
      padding: 10px 11px;
      background: rgba(15, 23, 42, 0.9);
      border: 1px solid rgba(148, 163, 184, 0.35);
      font-size: 12px;
    }
    .status-card-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 4px;
    }
    .status-label {
      font-size: 11px;
      color: var(--muted);
    }
    .status-value {
      font-size: 13px;
      font-weight: 500;
    }
    .status-meta {
      margin-top: 8px;
      font-size: 11px;
      color: var(--muted);
    }
    .footer {
      margin-top: 18px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      font-size: 11px;
      color: var(--muted);
    }
    .footer span strong {
      color: #e5e7eb;
    }
    .footer-pill {
      padding: 4px 10px;
      border-radius: 999px;
      background: rgba(15, 23, 42, 0.9);
      border: 1px dashed rgba(148, 163, 184, 0.45);
    }
    .tagline {
      font-size: 11px;
      color: var(--muted);
      margin-top: 10px;
    }
  </style>
</head>
<body>
  <main class="card">
    <div class="card-inner">
      <div class="badge">
        <span class="badge-dot"></span>
        Go backend is live
      </div>

      <h1 class="title">
        <span class="title-accent">GC</span>
        Go Backend Status Dashboard
      </h1>
      <p class="subtitle">
        Your Go API server is running correctly. Use the health check below to verify
        that the HTTP layer and PostgreSQL database are both healthy.
      </p>

      <div class="grid">
        <section>
          <p class="muted-label">Quick check</p>
          <button id="healthBtn" class="button">
            <span class="button-icon">✓</span>
            Run full health check
          </button>
          <p class="tagline">
            Runs <strong>HTTP</strong> and <strong>database</strong> checks, including a
            lightweight <code>SELECT 1</code> against PostgreSQL.
          </p>

          <div style="margin-top: 18px;">
            <div class="muted-label">Overall status</div>
            <div id="overallStatus" class="status-chip">
              <span class="status-dot"></span>
              Waiting for check…
            </div>
          </div>

          <div class="status-grid">
            <div class="status-card">
              <div class="status-card-header">
                <span class="status-label">HTTP server</span>
                <span id="httpStatus" class="status-value">–</span>
              </div>
              <div class="status-meta" id="httpMeta">No check has been run yet.</div>
            </div>
            <div class="status-card">
              <div class="status-card-header">
                <span class="status-label">Database</span>
                <span id="dbStatus" class="status-value">–</span>
              </div>
              <div class="status-meta" id="dbMeta">No check has been run yet.</div>
            </div>
          </div>
        </section>

        <aside>
          <p class="muted-label">Server info</p>
          <div class="pill">
            <div style="width:6px;height:6px;border-radius:999px;background:#22c55e;"></div>
            <span>Server running</span>
          </div>

          <div style="margin-top: 12px;">
            <div class="muted-label">Health endpoint</div>
            <div class="code">GET <strong>/health</strong></div>
          </div>

          <div style="margin-top: 12px;">
            <div class="muted-label">Database probe</div>
            <div class="code">SELECT 1</div>
          </div>

          <div style="margin-top: 12px;">
            <div class="muted-label">Timestamp</div>
            <div class="code">{{ .Now }}</div>
          </div>
        </aside>
      </div>

      <div class="footer">
        <span>
          Connected to <strong>PostgreSQL</strong> using GORM. This page is served directly from your Go backend.
        </span>
        <span class="footer-pill">
          Use this only for diagnostics in non-production environments.
        </span>
      </div>
    </div>
  </main>

  <script>
    const btn = document.getElementById("healthBtn");
    const overall = document.getElementById("overallStatus");
    const httpStatus = document.getElementById("httpStatus");
    const httpMeta = document.getElementById("httpMeta");
    const dbStatus = document.getElementById("dbStatus");
    const dbMeta = document.getElementById("dbMeta");

    function setChip(ok, message) {
      overall.classList.remove("status-chip--danger");
      const dot = overall.querySelector(".status-dot");
      dot.classList.remove("status-dot--danger");
      if (!ok) {
        overall.classList.add("status-chip--danger");
        dot.classList.add("status-dot--danger");
      }
      overall.lastChild.nodeValue = " " + message;
    }

    btn.addEventListener("click", async () => {
      setChip(true, "Checking…");
      httpStatus.textContent = "…";
      httpMeta.textContent = "Performing health check.";
      dbStatus.textContent = "…";
      dbMeta.textContent = "Testing database connection.";
      try {
        const res = await fetch("/health", { headers: { "Accept": "application/json" } });
        const data = await res.json();

        const ok = data && data.status === "ok" && data.db && data.db.status === "ok";
        setChip(ok, ok ? "All systems operational" : "Issues detected");

        httpStatus.textContent = data?.http?.status || data?.status || "unknown";
        httpMeta.textContent = data?.http?.details || "HTTP server responded to /health.";

        dbStatus.textContent = data?.db?.status || "unknown";
        dbMeta.textContent = data?.db?.details || data?.db?.error || "No extra details.";
      } catch (err) {
        setChip(false, "Health check failed");
        httpStatus.textContent = "error";
        httpMeta.textContent = "Failed to reach /health: " + err;
        dbStatus.textContent = "unknown";
        dbMeta.textContent = "Database status is unknown because the health request failed.";
      }
    });
  </script>
</body>
</html>
`))
	r.SetHTMLTemplate(tmpl)

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Now": time.Now().Format(time.RFC1123),
		})
	})

	r.GET("/health", func(c *gin.Context) {
		httpStatus := "ok"
		httpDetails := "HTTP server is responding."

		dbStatus := "ok"
		dbDetails := "Database connection is healthy."

		if db.DB == nil {
			dbStatus = "down"
			dbDetails = "Global DB handle is nil (not connected)."
		} else {
			var one int
			if err := db.DB.Raw("SELECT 1").Scan(&one).Error; err != nil || one != 1 {
				dbStatus = "down"
				if err != nil {
					dbDetails = "SELECT 1 failed: " + err.Error()
				} else {
					dbDetails = "SELECT 1 returned unexpected value."
				}
			}
		}

		status := "ok"
		if dbStatus != "ok" {
			status = "degraded"
		}

		c.JSON(http.StatusOK, gin.H{
			"status": status,
			"http": gin.H{
				"status":  httpStatus,
				"details": httpDetails,
			},
			"db": gin.H{
				"status":  dbStatus,
				"details": dbDetails,
			},
		})
	})

	// Superadmin login via simple REST endpoint.
	// This authenticates the seeded "superadmin" user using their email & password.
	r.POST("/api/superadmin/login", func(c *gin.Context) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "email and password are required",
			})
			return
		}

		if db.DB == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "database not initialized",
			})
			return
		}

		// Look up the superadmin role.
		var role models.Role
		if err := db.DB.Where("name = ?", "superadmin").First(&role).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error":   "superadmin account not configured",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to lookup superadmin role",
			})
			return
		}

		// Find the superadmin user by email + role.
		email := strings.ToLower(strings.TrimSpace(req.Email))
		var user models.User
		if err := db.DB.Where("role_id = ? AND LOWER(email) = ?", role.ID, email).First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"error":   "invalid email or password",
				})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to lookup user",
			})
			return
		}

		// Verify password using bcrypt hash from the seed script.
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "invalid email or password",
			})
			return
		}

		// Generate a fresh auth token and persist it on the user record.
		token, err := generateAuthToken()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to generate auth token",
			})
			return
		}

		if err := db.DB.Model(&user).Update("auth_token", token).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to persist auth token",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"token":   token,
			"user": gin.H{
				"id":    user.ID,
				"uid":   user.UID,
				"email": user.Email,
				"name":  user.Name,
				"role":  "superadmin",
			},
		})
	})

	// Superadmin dashboard aggregates: global counts and per-institute counts.
	r.GET("/api/superadmin/dashboard", func(c *gin.Context) {
		_, ok := requireSuperadmin(c)
		if !ok {
			return
		}

		if db.DB == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "database not initialized",
			})
			return
		}

		// Load role IDs for quick filtering.
		var roles []models.Role
		if err := db.DB.Where("name IN ?", []string{"admin", "teacher", "student", "staff"}).Find(&roles).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to load roles",
			})
			return
		}
		var adminRoleID, teacherRoleID, studentRoleID, staffRoleID uint
		for _, rRole := range roles {
			switch rRole.Name {
			case "admin":
				adminRoleID = rRole.ID
			case "teacher":
				teacherRoleID = rRole.ID
			case "student":
				studentRoleID = rRole.ID
			case "staff":
				staffRoleID = rRole.ID
			}
		}

		// Global counts.
		var totalStudents, totalTeachers, totalAdmins, totalStaff int64
		if studentRoleID != 0 {
			db.DB.Model(&models.User{}).Where("role_id = ?", studentRoleID).Count(&totalStudents)
		}
		if teacherRoleID != 0 {
			db.DB.Model(&models.User{}).Where("role_id = ?", teacherRoleID).Count(&totalTeachers)
		}
		if adminRoleID != 0 {
			db.DB.Model(&models.User{}).Where("role_id = ?", adminRoleID).Count(&totalAdmins)
		}
		if staffRoleID != 0 {
			db.DB.Model(&models.User{}).Where("role_id = ?", staffRoleID).Count(&totalStaff)
		}

		// Per institute counts.
		var institutes []models.Institiue
		if err := db.DB.Find(&institutes).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   "failed to load institutes",
			})
			return
		}

		type instCounts struct {
			ID           uint   `json:"id"`
			Name         string `json:"name"`
			Host         string `json:"host"`
			Country      string `json:"country"`
			TeacherCount int64  `json:"teacherCount"`
			StudentCount int64  `json:"studentCount"`
			AdminCount   int64  `json:"adminCount"`
			StaffCount   int64  `json:"staffCount"`
		}

		out := make([]instCounts, 0, len(institutes))
		for _, inst := range institutes {
			var tCount, sCount, aCount, stCount int64
			if teacherRoleID != 0 {
				db.DB.Model(&models.User{}).
					Where("institute_id = ? AND role_id = ?", inst.ID, teacherRoleID).
					Count(&tCount)
			}
			if studentRoleID != 0 {
				db.DB.Model(&models.User{}).
					Where("institute_id = ? AND role_id = ?", inst.ID, studentRoleID).
					Count(&sCount)
			}
			if adminRoleID != 0 {
				db.DB.Model(&models.User{}).
					Where("institute_id = ? AND role_id = ?", inst.ID, adminRoleID).
					Count(&aCount)
			}
			if staffRoleID != 0 {
				db.DB.Model(&models.User{}).
					Where("institute_id = ? AND role_id = ?", inst.ID, staffRoleID).
					Count(&stCount)
			}

			out = append(out, instCounts{
				ID:           inst.ID,
				Name:         inst.Name,
				Host:         inst.Host,
				Country:      inst.Country,
				TeacherCount: tCount,
				StudentCount: sCount,
				AdminCount:   aCount,
				StaffCount:   stCount,
			})
		}

		// Simple feature access distribution derived from totals.
		feature := []gin.H{
			{
				"name":     "Dashboard",
				"students": totalStudents,
				"teachers": totalTeachers,
				"admins":   totalAdmins,
			},
			{
				"name":     "Courses",
				"students": totalStudents / 2,
				"teachers": totalTeachers,
				"admins":   0,
			},
			{
				"name":     "Tests",
				"students": totalStudents / 3,
				"teachers": totalTeachers / 2,
				"admins":   0,
			},
			{
				"name":     "AI Learning",
				"students": totalStudents / 4,
				"teachers": totalTeachers / 4,
				"admins":   1,
			},
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"totals": gin.H{
				"students":    totalStudents,
				"teachers":    totalTeachers,
				"admins":      totalAdmins,
				"staff":       totalStaff,
				"roleChanges": 47, // still demo for now
			},
			"institutes":                out,
			"featureAccessDistribution": feature,
		})
	})

	// Superadmin: list all institutes with current theme/colors.
	r.GET("/api/superadmin/institutes", func(c *gin.Context) {
		if _, ok := requireSuperadmin(c); !ok {
			return
		}
		if db.DB == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "database not initialized"})
			return
		}
		var institutes []models.Institiue
		if err := db.DB.Find(&institutes).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to load institutes"})
			return
		}
		out := make([]gin.H, 0, len(institutes))
		for _, inst := range institutes {
			out = append(out, gin.H{
				"id":             inst.ID,
				"name":           inst.Name,
				"host":           inst.Host,
				"country":        inst.Country,
				"primaryColor":   inst.PrimaryColor,
				"secondaryColor": inst.SecondaryColor,
				"accentColor":    inst.AccentColor,
				"textColor":      inst.TextColor,
				"themeName":      inst.ThemeName,
				"customCSS":      inst.CustomCSS,
				"ssl":            inst.SSL,
			})
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "institutes": out})
	})

	// Superadmin: update theme/colors for a specific institute by ID.
	r.PATCH("/api/superadmin/institutes/:id/theme", func(c *gin.Context) {
		if _, ok := requireSuperadmin(c); !ok {
			return
		}
		if db.DB == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "database not initialized"})
			return
		}
		id := strings.TrimSpace(c.Param("id"))
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "id is required"})
			return
		}
		var inst models.Institiue
		if err := db.DB.Where("id = ?", id).First(&inst).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "institute not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to query institute"})
			return
		}

		type req struct {
			PrimaryColor   *string `json:"primaryColor"`
			SecondaryColor *string `json:"secondaryColor"`
			AccentColor    *string `json:"accentColor"`
			TextColor      *string `json:"textColor"`
			ThemeName      *string `json:"themeName"`
			CustomCSS      *string `json:"customCSS"`
		}
		var body req
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid json body"})
			return
		}
		updates := map[string]any{}
		if body.PrimaryColor != nil {
			updates["primary_color"] = strings.TrimSpace(*body.PrimaryColor)
		}
		if body.SecondaryColor != nil {
			updates["secondary_color"] = strings.TrimSpace(*body.SecondaryColor)
		}
		if body.AccentColor != nil {
			updates["accent_color"] = strings.TrimSpace(*body.AccentColor)
		}
		if body.TextColor != nil {
			updates["text_color"] = strings.TrimSpace(*body.TextColor)
		}
		if body.ThemeName != nil {
			updates["theme_name"] = strings.TrimSpace(*body.ThemeName)
		}
		if body.CustomCSS != nil {
			updates["custom_css"] = *body.CustomCSS
		}
		if len(updates) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "no fields to update"})
			return
		}

		if err := db.DB.Model(&inst).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to update institute"})
			return
		}
		_ = db.DB.Where("id = ?", inst.ID).First(&inst).Error

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"institute": gin.H{
				"id":             inst.ID,
				"name":           inst.Name,
				"host":           inst.Host,
				"country":        inst.Country,
				"primaryColor":   inst.PrimaryColor,
				"secondaryColor": inst.SecondaryColor,
				"accentColor":    inst.AccentColor,
				"textColor":      inst.TextColor,
				"themeName":      inst.ThemeName,
				"customCSS":      inst.CustomCSS,
				"ssl":            inst.SSL,
			},
		})
	})

	// Public API: resolve institute information based on host for multi-tenant frontend.
	r.GET("/api/institute", func(c *gin.Context) {
		inst, ok := resolveInstituteByHost(c)
		if !ok {
			return
		}

		// Shape the response explicitly so the frontend gets stable JSON field names.
		c.JSON(http.StatusOK, gin.H{
			"id":             inst.ID,
			"name":           inst.Name,
			"host":           inst.Host,
			"primaryColor":   inst.PrimaryColor,
			"secondaryColor": inst.SecondaryColor,
			"accentColor":    inst.AccentColor,
			"textColor":      inst.TextColor,
			"themeName":      inst.ThemeName,
			"customJS":       inst.CustomJS,
			"customCSS":      inst.CustomCSS,
			"ssl":            inst.SSL,
			"country":        inst.Country,
		})
	})

	// Public API: update institute theme/colors for the resolved host.
	// NOTE: This is currently unauthenticated; lock it down before production use.
	r.PATCH("/api/institute/theme", func(c *gin.Context) {
		// Lock down: only superadmin can change theme/colors.
		if _, ok := requireSuperadmin(c); !ok {
			return
		}

		inst, ok := resolveInstituteByHost(c)
		if !ok {
			return
		}

		type req struct {
			PrimaryColor   *string `json:"primaryColor"`
			SecondaryColor *string `json:"secondaryColor"`
			AccentColor    *string `json:"accentColor"`
			TextColor      *string `json:"textColor"`
			ThemeName      *string `json:"themeName"`
			CustomCSS      *string `json:"customCSS"`
		}
		var body req
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json body"})
			return
		}

		updates := map[string]any{}
		if body.PrimaryColor != nil {
			updates["primary_color"] = strings.TrimSpace(*body.PrimaryColor)
		}
		if body.SecondaryColor != nil {
			updates["secondary_color"] = strings.TrimSpace(*body.SecondaryColor)
		}
		if body.AccentColor != nil {
			updates["accent_color"] = strings.TrimSpace(*body.AccentColor)
		}
		if body.TextColor != nil {
			updates["text_color"] = strings.TrimSpace(*body.TextColor)
		}
		if body.ThemeName != nil {
			updates["theme_name"] = strings.TrimSpace(*body.ThemeName)
		}
		if body.CustomCSS != nil {
			updates["custom_css"] = *body.CustomCSS
		}

		if len(updates) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "no fields to update"})
			return
		}

		if err := db.DB.Model(&inst).Updates(updates).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update institute"})
			return
		}

		// Reload updated record
		_ = db.DB.Where("id = ?", inst.ID).First(inst).Error

		c.JSON(http.StatusOK, gin.H{
			"id":             inst.ID,
			"name":           inst.Name,
			"host":           inst.Host,
			"primaryColor":   inst.PrimaryColor,
			"secondaryColor": inst.SecondaryColor,
			"accentColor":    inst.AccentColor,
			"textColor":      inst.TextColor,
			"themeName":      inst.ThemeName,
			"customJS":       inst.CustomJS,
			"customCSS":      inst.CustomCSS,
			"ssl":            inst.SSL,
			"country":        inst.Country,
		})
	})

	// Public API: tenant-aware login for all roles.
	// - Resolves institute via host header.
	// - Superadmin can login from any institute/host.
	// - Other roles can only login if their institute_id matches the resolved institute.
	r.POST("/api/login", func(c *gin.Context) {
		if db.DB == nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "database not initialized"})
			return
		}

		inst, ok := resolveInstituteByHost(c)
		if !ok {
			return
		}

		type req struct {
			UID      string `json:"uid"`
			Password string `json:"password"`
		}
		var body req
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "invalid json body"})
			return
		}

		uid := strings.TrimSpace(body.UID)
		pw := body.Password
		if uid == "" || pw == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "uid and password are required"})
			return
		}

		var user models.User
		if err := db.DB.Where("uid = ?", uid).First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid credentials"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to query user"})
			return
		}

		role, okRole := loadRoleByID(user.RoleID)
		if !okRole || role == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "role not configured"})
			return
		}

		// Enforce tenant scoping (except superadmin).
		if role.Name != "superadmin" && user.InstituteID != inst.ID {
			c.JSON(http.StatusForbidden, gin.H{
				"success":   false,
				"error":     "user not allowed for this institute",
				"institute": inst.ID,
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(pw)); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid credentials"})
			return
		}

		token, err := generateAuthToken()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to generate auth token"})
			return
		}
		if err := db.DB.Model(&user).Update("auth_token", token).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "failed to persist auth token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"token":   token,
			"user": gin.H{
				"id":          user.ID,
				"uid":         user.UID,
				"email":       user.Email,
				"name":        user.Name,
				"role":        role.Name,
				"instituteId": user.InstituteID,
			},
			"institute": gin.H{
				"id":             inst.ID,
				"name":           inst.Name,
				"host":           inst.Host,
				"primaryColor":   inst.PrimaryColor,
				"secondaryColor": inst.SecondaryColor,
				"themeName":      inst.ThemeName,
				"country":        inst.Country,
			},
		})
	})

	r.GET("/greet", func(c *gin.Context) {
		name := c.Query("name")
		if name == "" {
			name = "there"
		}
		loc := locale.LocalizerFrom(c)
		msg, _ := loc.Localize(&goi18n.LocalizeConfig{
			MessageID: "greeting",
			TemplateData: map[string]string{
				"Name": name,
			},
		})
		if msg == "" {
			msg = "Hello, " + name + "!"
		}
		c.JSON(http.StatusOK, gin.H{"message": msg})
	})

	return r
}
