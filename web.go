package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Commit Git提交记录
type Commit struct {
	Hash    string `json:"hash"`
	Author  string `json:"author"`
	Date    string `json:"date"`
	Message string `json:"message"`
}

// PackageChange 包的变更信息
type PackageChange struct {
	Package     string   `json:"package"`
	ArtifactID  string   `json:"artifact_id"`
	Version     string   `json:"version"`
	Commits     []Commit `json:"commits"`
	CommitCount int      `json:"commit_count"`
}

// APIChangeDetector 检测器
type APIChangeDetector struct {
	ProjectRoot string
	GitRepoRoot string
	Hours       int // 改为按小时计算
	APIPackages []string
}

// NewAPIChangeDetector 创建检测器
func NewAPIChangeDetector(projectRoot string, hours int) *APIChangeDetector {
	return &APIChangeDetector{
		ProjectRoot: projectRoot,
		Hours:       hours,
		APIPackages: make([]string, 0),
	}
}

// FindGitRepoRoot 查找Git仓库
func (d *APIChangeDetector) FindGitRepoRoot() error {
	gitDir := filepath.Join(d.ProjectRoot, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		d.GitRepoRoot = d.ProjectRoot
		return nil
	}

	apiPath := filepath.Join(d.ProjectRoot, "nest-api")
	gitDir = filepath.Join(apiPath, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		d.GitRepoRoot = apiPath
		return nil
	}

	return fmt.Errorf("未找到Git仓库")
}

// FindAPIPackages 查找API包
func (d *APIChangeDetector) FindAPIPackages() error {
	entries, err := os.ReadDir(d.GitRepoRoot)
	if err != nil {
		return fmt.Errorf("无法读取目录: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		dirName := entry.Name()
		if strings.HasPrefix(dirName, "nest-api-") {
			pkgPath := filepath.Join(d.GitRepoRoot, dirName)
			pomPath := filepath.Join(pkgPath, "pom.xml")
			if _, err := os.Stat(pomPath); err == nil {
				d.APIPackages = append(d.APIPackages, pkgPath)
			}
		}
	}
	return nil
}

// GetGitChanges 获取Git变更 (按小时)
func (d *APIChangeDetector) GetGitChanges(packagePath string) ([]Commit, error) {
	// 计算时间点
	sinceTime := time.Now().Add(-time.Duration(d.Hours) * time.Hour)
	sinceStr := sinceTime.Format("2006-01-02 15:04:05")

	relPath, _ := filepath.Rel(d.GitRepoRoot, packagePath)
	gitPath := filepath.ToSlash(relPath)

	cmd := exec.Command("git", "log",
		fmt.Sprintf("--since=%s", sinceStr),
		"--pretty=format:%h|%an|%ad|%s",
		"--date=short",
		"--", gitPath)
	cmd.Dir = d.GitRepoRoot

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	commits := make([]Commit, 0)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) == 4 {
			commits = append(commits, Commit{
				Hash:    parts[0],
				Author:  parts[1],
				Date:    parts[2],
				Message: parts[3],
			})
		}
	}
	return commits, nil
}

// GetMavenInfo 从pom.xml读取信息
func (d *APIChangeDetector) GetMavenInfo(packagePath string) (artifactId, version string) {
	pomPath := filepath.Join(packagePath, "pom.xml")
	file, err := os.Open(pomPath)
	if err != nil {
		return "未知", "未知版本"
	}
	defer file.Close()

	artifactId = "未知"
	version = "未知版本"
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "<artifactId>") && !strings.Contains(line, "${") {
			start := strings.Index(line, "<artifactId>") + len("<artifactId>")
			end := strings.Index(line, "</artifactId>")
			if end > start {
				artifactId = line[start:end]
			}
		}
		if strings.Contains(line, "<version>") && !strings.Contains(line, "${") && !strings.Contains(line, "<dependency>") {
			start := strings.Index(line, "<version>") + len("<version>")
			end := strings.Index(line, "</version>")
			if end > start {
				version = line[start:end]
				break
			}
		}
	}
	return artifactId, version
}

// DetectChanges 检测变更
func (d *APIChangeDetector) DetectChanges() ([]PackageChange, error) {
	results := make([]PackageChange, 0)
	for _, pkgPath := range d.APIPackages {
		commits, err := d.GetGitChanges(pkgPath)
		if err != nil {
			continue
		}
		if len(commits) > 0 {
			artifactId, version := d.GetMavenInfo(pkgPath)
			relPath, _ := filepath.Rel(d.GitRepoRoot, pkgPath)
			results = append(results, PackageChange{
				Package:     relPath,
				ArtifactID:  artifactId,
				Version:     version,
				Commits:     commits,
				CommitCount: len(commits),
			})
		}
	}
	return results, nil
}

var htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>API变更检测器</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: 'Segoe UI', Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: white;
            border-radius: 10px;
            box-shadow: 0 10px 40px rgba(0,0,0,0.2);
            padding: 30px;
        }
        h1 {
            color: #333;
            margin-bottom: 30px;
            text-align: center;
        }
        .form-group {
            margin-bottom: 20px;
        }
        label {
            display: block;
            margin-bottom: 5px;
            color: #555;
            font-weight: bold;
        }
        input[type="text"], input[type="number"], select {
            width: 100%;
            padding: 12px;
            border: 2px solid #ddd;
            border-radius: 5px;
            font-size: 14px;
        }
        .time-selector {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 10px;
            margin-bottom: 15px;
        }
        .time-btn {
            background: #f0f0f0;
            border: 2px solid #ddd;
            padding: 12px;
            border-radius: 5px;
            cursor: pointer;
            text-align: center;
            transition: all 0.3s;
        }
        .time-btn:hover {
            background: #e0e0e0;
        }
        .time-btn.active {
            background: #667eea;
            color: white;
            border-color: #667eea;
        }
        .custom-time {
            display: none;
            margin-top: 15px;
            padding: 15px;
            background: #f8f9fa;
            border-radius: 5px;
        }
        .custom-time.show {
            display: block;
        }
        .custom-time-inputs {
            display: grid;
            grid-template-columns: 1fr 1fr 1fr;
            gap: 10px;
        }
        .custom-time-inputs input {
            padding: 8px;
        }
        button {
            background: #667eea;
            color: white;
            border: none;
            padding: 12px 30px;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
            margin-right: 10px;
        }
        button:hover {
            background: #5568d3;
        }
        .result {
            margin-top: 30px;
            display: none;
        }
        .result-item {
            background: #f8f9fa;
            padding: 20px;
            margin-bottom: 15px;
            border-radius: 5px;
            border-left: 4px solid #667eea;
        }
        .result-item h3 {
            color: #667eea;
            margin-bottom: 10px;
            font-size: 20px;
        }
        .result-item p {
            margin: 5px 0;
            color: #666;
        }
        .package-name {
            font-size: 24px;
            font-weight: bold;
            color: #333;
            margin-bottom: 15px;
        }
        .copy-btn {
            background: #28a745;
            color: white;
            border: none;
            padding: 8px 16px;
            border-radius: 4px;
            cursor: pointer;
            font-size: 14px;
            margin-top: 10px;
            display: inline-flex;
            align-items: center;
            gap: 5px;
        }
        .copy-btn:hover {
            background: #218838;
        }
        .copy-btn.copied {
            background: #6c757d;
        }
        .command-box {
            background: #2d2d2d;
            color: #f8f8f2;
            padding: 12px;
            border-radius: 5px;
            font-family: 'Courier New', monospace;
            font-size: 13px;
            margin: 10px 0;
            overflow-x: auto;
            white-space: pre-wrap;
            word-break: break-all;
        }
        .commits {
            margin-top: 10px;
            padding: 10px;
            background: white;
            border-radius: 3px;
        }
        .commit-item {
            padding: 8px;
            border-bottom: 1px solid #eee;
        }
        .commit-item:last-child {
            border-bottom: none;
        }
        .loading {
            text-align: center;
            padding: 20px;
            display: none;
        }
        .spinner {
            border: 4px solid #f3f3f3;
            border-top: 4px solid #667eea;
            border-radius: 50%;
            width: 40px;
            height: 40px;
            animation: spin 1s linear infinite;
            margin: 20px auto;
        }
        @keyframes spin {
            0% { transform: rotate(0deg); }
            100% { transform: rotate(360deg); }
        }
        .alert {
            padding: 15px;
            margin: 20px 0;
            border-radius: 5px;
        }
        .alert-success {
            background: #d4edda;
            color: #155724;
            border: 1px solid #c3e6cb;
        }
        .alert-error {
            background: #f8d7da;
            color: #721c24;
            border: 1px solid #f5c6cb;
        }
        .time-display {
            font-size: 12px;
            color: #666;
            margin-top: 5px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🔍 API变更检测器</h1>

        <div class="form-group">
            <label>📂 项目根目录:</label>
            <input type="text" id="path" placeholder="例如: D:\final\springpj" value="D:\final\springpj">
        </div>

        <div class="form-group">
            <label>⏰ 检测时间范围:</label>
            <div class="time-selector">
                <div class="time-btn" onclick="selectTime(1)">最近 1 小时</div>
                <div class="time-btn" onclick="selectTime(4)">最近 4 小时</div>
                <div class="time-btn" onclick="selectTime(24)">最近 1 天</div>
                <div class="time-btn" onclick="selectTime(72)">最近 3 天</div>
                <div class="time-btn active" onclick="selectTime(168)">最近 7 天</div>
                <div class="time-btn" onclick="selectTime(336)">最近 14 天</div>
                <div class="time-btn" onclick="selectTime(720)">最近 30 天</div>
                <div class="time-btn" onclick="toggleCustomTime()">⚙️ 自定义</div>
            </div>
            <div class="custom-time" id="customTime">
                <label>自定义时间范围:</label>
                <div class="custom-time-inputs">
                    <div>
                        <input type="number" id="customDays" placeholder="天" min="0" value="0">
                        <div class="time-display">天</div>
                    </div>
                    <div>
                        <input type="number" id="customHours" placeholder="小时" min="0" max="23" value="0">
                        <div class="time-display">小时</div>
                    </div>
                    <div>
                        <input type="number" id="customMinutes" placeholder="分钟" min="0" max="59" value="0">
                        <div class="time-display">分钟</div>
                    </div>
                </div>
            </div>
            <input type="hidden" id="hours" value="168">
            <div class="time-display" id="timeDisplay">当前选择: 最近 7 天</div>
        </div>

        <button onclick="detect()">🔍 开始检测</button>
        <button onclick="exportJSON()" id="exportBtn" style="display:none;">💾 导出JSON</button>

        <div class="loading" id="loading">
            <div class="spinner"></div>
            <p>正在检测中,请稍候...</p>
        </div>

        <div id="message"></div>

        <div class="result" id="result"></div>
    </div>

    <script>
        let changes = [];
        let customMode = false;

        function selectTime(hours) {
            customMode = false;
            document.getElementById('customTime').classList.remove('show');
            document.getElementById('hours').value = hours;
            
            // 更新按钮状态
            document.querySelectorAll('.time-btn').forEach(btn => {
                btn.classList.remove('active');
            });
            event.target.classList.add('active');
            
            // 更新时间显示
            updateTimeDisplay(hours);
        }

        function toggleCustomTime() {
            customMode = !customMode;
            const customDiv = document.getElementById('customTime');
            
            if (customMode) {
                customDiv.classList.add('show');
                document.querySelectorAll('.time-btn').forEach(btn => {
                    btn.classList.remove('active');
                });
                event.target.classList.add('active');
                calculateCustomTime();
            } else {
                customDiv.classList.remove('show');
            }
        }

        function calculateCustomTime() {
            const days = parseInt(document.getElementById('customDays').value) || 0;
            const hours = parseInt(document.getElementById('customHours').value) || 0;
            const minutes = parseInt(document.getElementById('customMinutes').value) || 0;
            
            const totalHours = days * 24 + hours + Math.floor(minutes / 60);
            document.getElementById('hours').value = totalHours;
            
            updateTimeDisplay(totalHours, true);
        }

        function updateTimeDisplay(hours, isCustom = false) {
            let display = '';
            
            if (isCustom) {
                const days = Math.floor(hours / 24);
                const remainingHours = hours % 24;
                const parts = [];
                if (days > 0) parts.push(days + ' 天');
                if (remainingHours > 0) parts.push(remainingHours + ' 小时');
                display = '自定义时间: ' + (parts.length > 0 ? parts.join(' ') : '0 小时');
            } else {
                if (hours < 24) {
                    display = '最近 ' + hours + ' 小时';
                } else {
                    const days = hours / 24;
                    display = '最近 ' + days + ' 天';
                }
            }
            
            document.getElementById('timeDisplay').textContent = '当前选择: ' + display;
        }

        // 监听自定义时间输入变化
        ['customDays', 'customHours', 'customMinutes'].forEach(id => {
            document.getElementById(id).addEventListener('input', () => {
                if (customMode) calculateCustomTime();
            });
        });

        function detect() {
            const path = document.getElementById('path').value;
            let hours = parseInt(document.getElementById('hours').value);

            if (!path) {
                showMessage('请输入项目路径', 'error');
                return;
            }

            if (hours <= 0) {
                showMessage('请选择有效的时间范围', 'error');
                return;
            }

            document.getElementById('loading').style.display = 'block';
            document.getElementById('result').style.display = 'none';
            document.getElementById('message').innerHTML = '';
            document.getElementById('exportBtn').style.display = 'none';

            fetch('/detect', {
                method: 'POST',
                headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({path: path, hours: hours})
            })
            .then(res => res.json())
            .then(data => {
                document.getElementById('loading').style.display = 'none';

                if (data.error) {
                    showMessage('❌ ' + data.error, 'error');
                    return;
                }

                changes = data.changes;

                if (changes.length === 0) {
                    showMessage('✅ 在指定时间范围内没有API包发生变更', 'success');
                    return;
                }

                showMessage('✅ 检测完成!发现 ' + changes.length + ' 个API包有变更', 'success');
                displayResults(changes);
                document.getElementById('exportBtn').style.display = 'inline-block';
            })
            .catch(err => {
                document.getElementById('loading').style.display = 'none';
                showMessage('❌ 检测失败: ' + err.message, 'error');
            });
        }

        function displayResults(changes) {
            let html = '<h2>📊 检测结果</h2>';

            changes.forEach((change, idx) => {
                html += '<div class="result-item">';
                
                // 突出显示包名
                html += '<div class="package-name">📦 ' + change.package + '</div>';
                
                // 其他信息
                html += '<p><strong>Artifact ID:</strong> ' + change.artifact_id + '</p>';
                html += '<p><strong>版本:</strong> ' + change.version + '</p>';
                html += '<p><strong>提交数:</strong> ' + change.commit_count + ' 次</p>';

                // 生成发布命令
                const deployCmd = 'cd D:\\final\\springpj\\nest-api\\' + change.package + ' ; mvn clean install org.apache.maven.plugins:maven-deploy-plugin:2.8:deploy -DskipTests';
                
                html += '<div class="command-box" id="cmd-' + idx + '">' + deployCmd + '</div>';
				html += '<button class="copy-btn" onclick="copyCommand(event, ' + idx + ', \'' + escapeHtml(deployCmd) + '\')">📋 复制发布命令</button>';

                html += '<div class="commits"><strong>最新提交:</strong>';
                change.commits.slice(0, 3).forEach((commit, i) => {
                    html += '<div class="commit-item">';
                    html += (i + 1) + '. [' + commit.date + '] ' + commit.message + '<br>';
                    html += '<small>作者: ' + commit.author + ' | Hash: ' + commit.hash + '</small>';
                    html += '</div>';
                });
                if (change.commits.length > 3) {
                    html += '<div class="commit-item"><em>...还有 ' + (change.commits.length - 3) + ' 次提交</em></div>';
                }
                html += '</div></div>';
            });

            document.getElementById('result').innerHTML = html;
            document.getElementById('result').style.display = 'block';
        }

        function escapeHtml(text) {
               return text.replace(/\\/g, '\\\\')  // 先把 \ 替换成 \\
               .replace(/'/g, "\\'")   // 再把 ' 替换成 \'
               .replace(/"/g, '\\"');  // 可选：处理双引号
        }

        function copyCommand(e, idx, cmd) {
			const btn = e.target;
		
			navigator.clipboard.writeText(cmd)
				.then(() => {
					btn.classList.add("copied");
					btn.textContent = "✔ 已复制";
					setTimeout(() => {
						btn.classList.remove("copied");
						btn.textContent = "📋 复制发布命令";
					}, 1500);
				})
				.catch(err => {
					alert("复制失败: " + err);
				});
        }

        function exportJSON() {
            if (changes.length === 0) return;

            const dataStr = JSON.stringify(changes, null, 2);
            const dataBlob = new Blob([dataStr], {type: 'application/json'});
            const url = URL.createObjectURL(dataBlob);
            const link = document.createElement('a');
            link.href = url;
            link.download = 'api-changes-' + new Date().getTime() + '.json';
            link.click();
            URL.revokeObjectURL(url);
            
            showMessage('✅ JSON文件已下载', 'success');
        }

        function showMessage(msg, type) {
            const alertClass = type === 'error' ? 'alert-error' : 'alert-success';
            document.getElementById('message').innerHTML = '<div class="alert ' + alertClass + '">' + msg + '</div>';
        }
    </script>
</body>
</html>
`

func main() {
	// HTTP路由
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		tmpl, _ := template.New("web").Parse(htmlTemplate)
		tmpl.Execute(w, nil)
	})

	http.HandleFunc("/detect", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method != "POST" {
			json.NewEncoder(w).Encode(map[string]interface{}{"error": "只支持POST请求"})
			return
		}

		var req struct {
			Path  string `json:"path"`
			Hours int    `json:"hours"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"error": "请求格式错误"})
			return
		}

		detector := NewAPIChangeDetector(req.Path, req.Hours)

		// 查找Git仓库
		if err := detector.FindGitRepoRoot(); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}

		// 查找API包
		if err := detector.FindAPIPackages(); err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}

		if len(detector.APIPackages) == 0 {
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":   "未找到任何API包",
				"changes": []PackageChange{},
			})
			return
		}

		// 检测变更
		changes, err := detector.DetectChanges()
		if err != nil {
			json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error()})
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"changes": changes,
		})
	})

	// 启动服务器 - 使用不常用端口 9527
	port := ":9527"
	fmt.Println("\n========================================")
	fmt.Println("    API变更检测器 Web版 v2.0")
	fmt.Println("========================================")
	fmt.Println("\n🚀 服务器启动成功!")
	fmt.Println("📱 请在浏览器中访问: http://localhost:9527")
	fmt.Println("🌐 或使用局域网IP访问: http://你的IP:9527")
	fmt.Println("⚠️  按 Ctrl+C 停止服务器")
	fmt.Println("========================================\n")

	if err := http.ListenAndServe(port, nil); err != nil {
		fmt.Println("❌ 启动失败:", err)
	}
}
