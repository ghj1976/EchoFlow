<!DOCTYPE html>
<html>
<head>
    <title>链接管理</title>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <style>
        body {
            font-family: Arial, sans-serif;
            margin: 20px;
            line-height: 1.6;
        }
        .container {
            max-width: 1000px;
            margin: 0 auto;
        }
        table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 20px;
        }
        th, td {
            border: 1px solid #ddd;
            padding: 8px;
            text-align: left;
        }
        th {
            background-color: #f2f2f2;
        }
        tr:nth-child(even) {
            background-color: #f9f9f9;
        }
        .form-group {
            margin-bottom: 15px;
        }
        label {
            display: inline-block;
            width: 80px;
            font-weight: bold;
        }
        input[type="text"] {
            padding: 8px;
            width: 300px;
            border: 1px solid #ddd;
            border-radius: 4px;
        }
        button {
            padding: 8px 15px;
            background-color: #4CAF50;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
        }
        button:hover {
            background-color: #45a049;
        }
        .danger {
            background-color: #f44336;
        }
        .danger:hover {
            background-color: #d32f2f;
        }
        .pagination {
            display: inline-block;
        }
        .pagination a {
            color: black;
            float: left;
            padding: 8px 16px;
            text-decoration: none;
            border: 1px solid #ddd;
        }
        .pagination a.active {
            background-color: #4CAF50;
            color: white;
            border: 1px solid #4CAF50;
        }
        .pagination a:hover:not(.active) {
            background-color: #ddd;
        }
        .pagination a:first-child {
            border-top-left-radius: 5px;
            border-bottom-left-radius: 5px;
        }
        .pagination a:last-child {
            border-top-right-radius: 5px;
            border-bottom-right-radius: 5px;
        }
        .alert {
            padding: 15px;
            margin-bottom: 20px;
            border: 1px solid transparent;
            border-radius: 4px;
        }
        .alert-success {
            color: #3c763d;
            background-color: #dff0d8;
            border-color: #d6e9c6;
        }
        .alert-error {
            color: #a94442;
            background-color: #f2dede;
            border-color: #ebccd1;
        }
        .hidden {
            display: none;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>链接管理</h1>
        
        <div id="alert" class="alert hidden"></div>
        
        <h2>添加/编辑链接</h2>
        <form id="linkForm">
            <input type="hidden" id="action" name="action" value="create">
            <input type="hidden" id="originalTitle" name="originalTitle" value="">
            
            <div class="form-group">
                <label for="title">标题:</label>
                <input type="text" id="title" name="title" required>
            </div>
            
            <div class="form-group">
                <label for="url">URL:</label>
                <input type="text" id="url" name="url" required>
            </div>
            
            <button type="submit" id="submitBtn">添加</button>
            <button type="button" id="cancelEdit" class="hidden" onclick="cancelEdit()">取消</button>
        </form>
        
        <h2>链接列表</h2>
        <table>
            <thead>
                <tr>
                    <th>标题</th>
                    <th>URL</th>
                    <th>操作</th>
                </tr>
            </thead>
            <tbody>
                {{range $key,$val := .links}}
                <tr id="row-{{$key}}">
                    <td>{{$key}}</td>
                    <td><a href="{{$val}}" target="_blank">{{$val}}</a></td>
                    <td>
                        <button onclick="editLink('{{$key}}', '{{$val}}')">编辑</button>
                        <button class="danger" onclick="deleteLink('{{$key}}')">删除</button>
                    </td>
                </tr>
                {{else}}
                <tr>
                    <td colspan="3">没有找到链接</td>
                </tr>
                {{end}}
            </tbody>
        </table>
        
        <div class="pagination">
            {{$page := .page}}
            {{$pageSize := .pageSize}}
            {{$total := .total}}
            {{$totalPages := div (add $total $pageSize -1) $pageSize}}
            
            {{if gt $page 1}}
                <a href="?page={{sub $page 1}}">&laquo;</a>
            {{else}}
                <a class="disabled">&laquo;</a>
            {{end}}
            
            {{range $i := seq 1 $totalPages}}
                {{if eq $i $page}}
                    <a class="active">{{$i}}</a>
                {{else}}
                    <a href="?page={{$i}}">{{$i}}</a>
                {{end}}
            {{end}}
            
            {{if lt $page $totalPages}}
                <a href="?page={{add $page 1}}">&raquo;</a>
            {{else}}
                <a class="disabled">&raquo;</a>
            {{end}}
        </div>
    </div>

    <script>
        function showAlert(message, isSuccess) {
            const alertDiv = document.getElementById('alert');
            alertDiv.textContent = message;
            alertDiv.className = isSuccess ? 'alert alert-success' : 'alert alert-error';
            alertDiv.classList.remove('hidden');
            
            setTimeout(() => {
                alertDiv.classList.add('hidden');
            }, 3000);
        }
        
        function editLink(title, url) {
            document.getElementById('action').value = 'update';
            document.getElementById('originalTitle').value = title;
            document.getElementById('title').value = title;
            document.getElementById('url').value = url;
            document.getElementById('submitBtn').textContent = '更新';
            document.getElementById('cancelEdit').classList.remove('hidden');
        }
        
        function cancelEdit() {
            document.getElementById('action').value = 'create';
            document.getElementById('originalTitle').value = '';
            document.getElementById('title').value = '';
            document.getElementById('url').value = '';
            document.getElementById('submitBtn').textContent = '添加';
            document.getElementById('cancelEdit').classList.add('hidden');
        }
        
        function deleteLink(title) {
            if (!confirm('确定要删除 "' + title + '" 吗？')) {
                return;
            }
            
            fetch(window.location.pathname, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: 'action=delete&title=' + encodeURIComponent(title)
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    const row = document.getElementById('row-' + title);
                    if (row) {
                        row.remove();
                    }
                    showAlert('删除成功', true);
                } else {
                    showAlert('删除失败: ' + data.message, false);
                }
            })
            .catch(error => {
                showAlert('请求失败: ' + error, false);
            });
        }
        
        document.getElementById('linkForm').addEventListener('submit', function(e) {
            e.preventDefault();
            
            const formData = new FormData(this);
            const params = new URLSearchParams();
            
            for (const [key, value] of formData.entries()) {
                params.append(key, value);
            }
            
            fetch(window.location.pathname, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/x-www-form-urlencoded',
                },
                body: params
            })
            .then(response => response.json())
            .then(data => {
                if (data.success) {
                    const action = document.getElementById('action').value;
                    const title = document.getElementById('title').value;
                    const url = document.getElementById('url').value;
                    
                    if (action === 'create') {
                        // 添加新行
                        const tbody = document.querySelector('tbody');
                        const newRow = document.createElement('tr');
                        newRow.id = 'row-' + title;
                        newRow.innerHTML = `
                            <td>${title}</td>
                            <td><a href="${url}" target="_blank">${url}</a></td>
                            <td>
                                <button onclick="editLink('${title}', '${url}')">编辑</button>
                                <button class="danger" onclick="deleteLink('${title}')">删除</button>
                            </td>
                        `;
                        tbody.appendChild(newRow);
                    } else if (action === 'update') {
                        // 更新现有行
                        const originalTitle = document.getElementById('originalTitle').value;
                        const row = document.getElementById('row-' + originalTitle);
                        if (row) {
                            row.id = 'row-' + title;
                            row.innerHTML = `
                                <td>${title}</td>
                                <td><a href="${url}" target="_blank">${url}</a></td>
                                <td>
                                    <button onclick="editLink('${title}', '${url}')">编辑</button>
                                    <button class="danger" onclick="deleteLink('${title}')">删除</button>
                                </td>
                            `;
                        }
                    }
                    
                    showAlert(action === 'create' ? '添加成功' : '更新成功', true);
                    cancelEdit();
                } else {
                    showAlert('操作失败: ' + data.message, false);
                }
            })
            .catch(error => {
                showAlert('请求失败: ' + error, false);
            });
        });
    </script>
</body>
</html>