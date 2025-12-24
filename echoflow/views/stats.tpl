<!DOCTYPE html>
<html>
<head>
    <title>消息历史统计</title>
    <meta charset="utf-8">
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <script src="https://cdn.jsdelivr.net/npm/jquery@3.6.0/dist/jquery.min.js"></script>
    <style>
        .chart-container {
            position: relative;
            height: 400px;
            margin-bottom: 20px;
        }
        .time-range-btn.active {
            font-weight: bold;
            background-color: #0d6efd;
            color: white;
        }
    </style>
</head>
<body>
    <div class="container mt-4">
        <h2>消息历史统计</h2>
        
        <div class="card mb-4">
            <div class="card-body">
                <div class="row">
                    <div class="col-md-3">
                        <label for="startDate" class="form-label">开始日期</label>
                        <input type="datetime-local" class="form-control" id="startDate" step="1" min="2024-04-01T00:00:00">

                    </div>
                    <div class="col-md-3">
                        <label for="endDate" class="form-label">结束日期</label>
                        <input type="datetime-local" class="form-control" id="endDate" step="1">
                    </div>
                    <div class="col-md-6 d-flex align-items-end">
                        <div class="btn-group" role="group">
                            <button type="button" class="btn btn-outline-primary time-range-btn" data-range="hourly">按小时</button>
                            <button type="button" class="btn btn-outline-primary time-range-btn active" data-range="daily">按天</button>
                            <button type="button" class="btn btn-outline-primary time-range-btn" data-range="weekly">按周</button>
                            <button type="button" class="btn btn-outline-primary time-range-btn" data-range="monthly">按月</button>
                        </div>
                        <button id="queryBtn" class="btn btn-primary ms-3">查询</button>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="card">
            <div class="card-body">
                <div class="chart-container">
                    <canvas id="statsChart"></canvas>
                </div>
            </div>
        </div>
    </div>

    <script>

        function formatDateTimeLocal(date) {
          const year = date.getFullYear();
          const month = String(date.getMonth() + 1).padStart(2, '0');
          const day = String(date.getDate()).padStart(2, '0');
          const hours = String(date.getHours()).padStart(2, '0');
          const minutes = String(date.getMinutes()).padStart(2, '0');
          const seconds = String(date.getSeconds()).padStart(2, '0');

          return `${year}-${month}-${day}T${hours}:${minutes}:${seconds}`;
        }

        $(document).ready(function() {

            const now = new Date();
            $('#startDate').max = formatDateTimeLocal(now);

            const sevenDaysAgoAtMidnight = new Date(now);
            sevenDaysAgoAtMidnight.setDate(now.getDate() - 7);
            sevenDaysAgoAtMidnight.setHours(0, 0, 0, 0); // 设置为 00:00:00.000            
            
            $('#startDate').val(formatDateTimeLocal(sevenDaysAgoAtMidnight));
            $('#endDate').val(formatDateTimeLocal(now));
            
            // 初始化图表
            let chart = initChart();
            
            // 加载初始数据
            loadData();
            
            // 查询按钮点击事件
            $('#queryBtn').click(function() {
                loadData();
            });
            
            // 时间范围按钮点击事件
            $('.time-range-btn').click(function() {
                $('.time-range-btn').removeClass('active');
                $(this).addClass('active');
                loadData();
            });
            
            // 初始化图表
            function initChart() {
                const ctx = document.getElementById('statsChart').getContext('2d');
                return new Chart(ctx, {
                    type: 'bar',
                    data: {
                        labels: [],
                        datasets: [{
                            label: '消息数量',
                            data: [],
                            backgroundColor: 'rgba(54, 162, 235, 0.5)',
                            borderColor: 'rgba(54, 162, 235, 1)',
                            borderWidth: 1
                        }]
                    },
                    options: {
                        responsive: true,
                        maintainAspectRatio: false,
                        scales: {
                            y: {
                                beginAtZero: true,
                                title: {
                                    display: true,
                                    text: '消息数量'
                                }
                            },
                            x: {
                                title: {
                                    display: true,
                                    text: '时间范围'
                                }
                            }
                        }
                    }
                });
            }
            
            // 加载数据
            function loadData() {
                const startDate = $('#startDate').val();
                const endDate = $('#endDate').val();
                const timeRange = $('.time-range-btn.active').data('range');

                $.get('/api/stats', {
                    start_time: startDate ,
                    end_time: endDate,
                    time_range: timeRange
                }, function(data) {
                    updateChart(chart, data);
                }).fail(function(error) {
                    console.error('Error fetching data:', error);
                    alert('获取数据失败: ' + error.responseJSON.error);
                });
            }
            
            // 更新图表
            function updateChart(chart, data) {
                const labels = data.data.map(item => item.time_range);
                const counts = data.data.map(item => item.count);
                
                chart.data.labels = labels;
                chart.data.datasets[0].data = counts;
                
                // 根据时间范围设置X轴标题
                let xAxisTitle = '时间范围';
                switch(data.time_range) {
                    case 'hourly': xAxisTitle = '小时'; break;
                    case 'daily': xAxisTitle = '日期'; break;
                    case 'weekly': xAxisTitle = '周'; break;
                    case 'monthly': xAxisTitle = '月份'; break;
                }
                
                chart.options.scales.x.title.text = xAxisTitle;
                chart.update();
            }
            
  
        });
    </script>
</body>
</html>