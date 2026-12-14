import React, { useEffect, useState } from 'react';
import {
  Alert,
  Badge,
  Button,
  Card,
  Col,
  ConfigProvider,
  Descriptions,
  Flex,
  Layout,
  Row,
  Space,
  Spin,
  Statistic,
  Tag,
  Tooltip,
  Typography,
  theme,
} from 'antd';
import {
  CloudServerOutlined,
  DashboardOutlined,
  MoonOutlined,
  ReloadOutlined,
  SunOutlined,
  ThunderboltOutlined,
  WifiOutlined,
} from '@ant-design/icons';

const { Header, Content, Footer } = Layout;
const { Title, Text } = Typography;
const THEME_KEY = 'pon-monitor-theme';

function initialDark() {
  const saved = localStorage.getItem(THEME_KEY);
  if (saved === 'dark') return true;
  if (saved === 'light') return false;
  return Boolean(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
}

function fmt(value, digits = 2) {
  if (value === null || value === undefined || Number.isNaN(Number(value))) return '--';
  return Number(value).toFixed(digits);
}

function fmtInt(value) {
  if (value === null || value === undefined) return '--';
  return Number(value).toLocaleString('zh-CN');
}

function powerColor(value, kind) {
  if (value === null || value === undefined) return undefined;
  if (kind === 'rx') {
    if (value < -27) return '#cf1322';
    if (value < -24) return '#d46b08';
    return '#3f8600';
  }
  if (value < -3) return '#d46b08';
  return '#3f8600';
}

function Dashboard({ dark, setDark }) {
  const { token } = theme.useToken();
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [lastUpdated, setLastUpdated] = useState(null);

  async function load() {
    try {
      const resp = await fetch('/api/status', { cache: 'no-store' });
      if (!resp.ok) throw new Error(`HTTP ${resp.status}`);
      const json = await resp.json();
      setData(json);
      setError('');
      setLastUpdated(new Date());
    } catch (e) {
      setError(String(e.message || e));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    const timer = setInterval(load, 5000);
    return () => clearInterval(timer);
  }, []);

  const pon = data?.pon || {};
  const device = data?.device || {};
  const linkUp = pon.link_up === true;
  const authOk = pon.auth_status === 1;
  const rx = pon.rx_power_dbm;
  const tx = pon.tx_power_dbm;
  const txLatest = pon.tx_power_latest_dbm;
  const temp = pon.temperature_c;
  const volt = pon.voltage_v;
  const bias = pon.bias_current_ma;

  const cardStyle = { height: '100%' };
  const valueStyle = (color) => ({ color, fontSize: 28, fontWeight: 600 });

  return (
    <Layout style={{ minHeight: '100vh', background: token.colorBgLayout }}>
      <Header
        style={{
          height: 'auto',
          minHeight: 64,
          padding: '12px 24px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          flexWrap: 'wrap',
          gap: 12,
          background: token.colorBgContainer,
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
        }}
      >
        <Space size="middle" wrap>
          <DashboardOutlined style={{ fontSize: 24, color: token.colorPrimary }} />
          <Title level={4} style={{ margin: 0 }}>
            MSG2200C EPON Monitor
          </Title>
          <Tag color={linkUp ? 'green' : 'red'}>{linkUp ? '链路 UP' : '链路 DOWN'}</Tag>
        </Space>
        <Space wrap>
          <Text type="secondary">每 5 秒自动刷新</Text>
          <Tooltip title="立即刷新">
            <Button icon={<ReloadOutlined />} onClick={load} />
          </Tooltip>
          <Tooltip title={dark ? '切换浅色' : '切换深色'}>
            <Button icon={dark ? <SunOutlined /> : <MoonOutlined />} onClick={() => setDark(!dark)} />
          </Tooltip>
        </Space>
      </Header>

      <Content style={{ width: '100%', maxWidth: 1440, margin: '0 auto', padding: 24 }}>
        {error && (
          <Alert
            type="error"
            showIcon
            message="获取监控数据失败"
            description={error}
            style={{ marginBottom: 16 }}
          />
        )}

        {loading && !data ? (
          <Flex justify="center" align="center" gap={12} style={{ minHeight: 320 }}>
            <Spin size="large" />
            <Text type="secondary">正在读取 PON 状态...</Text>
          </Flex>
        ) : (
          <>
            <Row gutter={[16, 16]}>
              <Col xs={24} sm={12} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title={
                      <Space>
                        <CloudServerOutlined />
                        接入类型
                      </Space>
                    }
                    value={pon.access_type || '--'}
                    valueStyle={valueStyle(pon.access_type === 'EPON' ? '#1677ff' : undefined)}
                  />
                  <Text type="secondary">/proc/xpon/ponInfo Mode</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title={
                      <Space>
                        <WifiOutlined />
                        PON 链路
                      </Space>
                    }
                    value={linkUp ? 'UP' : 'DOWN'}
                    valueStyle={valueStyle(linkUp ? '#3f8600' : '#cf1322')}
                    prefix={<Badge status={linkUp ? 'success' : 'error'} />}
                  />
                  <Text type="secondary">MPCP：{pon.mpcp_state || '--'}</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="认证状态"
                    value={authOk ? '已认证' : '未认证'}
                    valueStyle={valueStyle(authOk ? '#3f8600' : '#cf1322')}
                  />
                  <Text type="secondary">
                    authStatus：{pon.auth_status ?? '--'} · LOS：{pon.los ?? '--'}
                  </Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="设备运行时间"
                    value={device.uptime_human || '--'}
                    valueStyle={{ fontSize: 24, fontWeight: 600 }}
                  />
                  <Text type="secondary">{device.hostname || '--'}</Text>
                </Card>
              </Col>
            </Row>

            <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="PON 收包 / 发包"
                    value={`${fmtInt(pon.rx_packets)} / ${fmtInt(pon.tx_packets)}`}
                    valueStyle={{ fontSize: 22, fontWeight: 600 }}
                  />
                  <Text type="secondary">RX / TX packets</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title={
                      <Space>
                        <ThunderboltOutlined />
                        接收光功率
                      </Space>
                    }
                    value={fmt(rx)}
                    suffix="dBm"
                    valueStyle={valueStyle(powerColor(rx, 'rx'))}
                  />
                  <Text type="secondary">当前收光</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title={
                      <Space>
                        <ThunderboltOutlined />
                        发送光功率
                      </Space>
                    }
                    value={fmt(tx)}
                    suffix="dBm"
                    valueStyle={valueStyle(powerColor(tx, 'tx'))}
                  />
                  <Text type="secondary">最近采样：{fmt(txLatest)} dBm（突发峰值取 60s 最大）</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="温度"
                    value={fmt(temp, 2)}
                    suffix="°C"
                    valueStyle={valueStyle(temp != null && temp > 70 ? '#cf1322' : undefined)}
                  />
                  <Text type="secondary">光模块温度</Text>
                </Card>
              </Col>
            </Row>

            <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="电压"
                    value={fmt(volt, 3)}
                    suffix="V"
                    valueStyle={{ fontSize: 28, fontWeight: 600 }}
                  />
                  <Text type="secondary">光模块供电</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="偏置电流"
                    value={fmt(bias, 2)}
                    suffix="mA"
                    valueStyle={{ fontSize: 28, fontWeight: 600 }}
                  />
                  <Text type="secondary">激光偏置</Text>
                </Card>
              </Col>
              <Col xs={24} sm={12} lg={8} xl={6}>
                <Card size="small" style={cardStyle}>
                  <Statistic
                    title="LOS"
                    value={pon.los === 0 ? '正常' : (pon.los ?? '--')}
                    valueStyle={valueStyle(pon.los === 0 ? '#3f8600' : '#cf1322')}
                  />
                  <Text type="secondary">Loss of Signal</Text>
                </Card>
              </Col>
            </Row>

            <Card size="small" style={{ marginTop: 16 }} title="设备详情">
              <Descriptions column={{ xs: 1, sm: 2, md: 3 }} size="small" bordered>
                <Descriptions.Item label="主机名">{device.hostname || '--'}</Descriptions.Item>
                <Descriptions.Item label="运行时间">{device.uptime_human || '--'}</Descriptions.Item>
                <Descriptions.Item label="运行秒数">{fmtInt(device.uptime_seconds)}</Descriptions.Item>
                <Descriptions.Item label="接入类型">{pon.access_type || '--'}</Descriptions.Item>
                <Descriptions.Item label="MPCP 状态">{pon.mpcp_state || '--'}</Descriptions.Item>
                <Descriptions.Item label="authStatus">{pon.auth_status ?? '--'}</Descriptions.Item>
                <Descriptions.Item label="LOS">{pon.los ?? '--'}</Descriptions.Item>
                <Descriptions.Item label="TX 包数">{fmtInt(pon.tx_packets)}</Descriptions.Item>
                <Descriptions.Item label="RX 包数">{fmtInt(pon.rx_packets)}</Descriptions.Item>
                <Descriptions.Item label="更新时间">
                  {lastUpdated ? lastUpdated.toLocaleString('zh-CN') : '--'}
                </Descriptions.Item>
              </Descriptions>
              {data?.errors?.length > 0 && (
                <Alert
                  style={{ marginTop: 16 }}
                  type="warning"
                  showIcon
                  message="部分采集项异常"
                  description={data.errors.join('；')}
                />
              )}
            </Card>
          </>
        )}
      </Content>

      <Footer style={{ textAlign: 'center', color: token.colorTextSecondary }}>
        PON Monitor · Prometheus 指标：<Text code>/metrics</Text> · 数据每 5 秒刷新
      </Footer>
    </Layout>
  );
}

export default function App() {
  const [dark, setDark] = useState(initialDark);

  useEffect(() => {
    localStorage.setItem(THEME_KEY, dark ? 'dark' : 'light');
  }, [dark]);

  useEffect(() => {
    const mq = window.matchMedia ? window.matchMedia('(prefers-color-scheme: dark)') : null;
    if (!mq || localStorage.getItem(THEME_KEY)) return undefined;
    const handler = (event) => setDark(event.matches);
    mq.addEventListener?.('change', handler);
    return () => mq.removeEventListener?.('change', handler);
  }, []);

  return (
    <ConfigProvider
      theme={{
        algorithm: dark ? theme.darkAlgorithm : theme.defaultAlgorithm,
        token: { colorPrimary: '#1677ff', borderRadius: 8 },
      }}
    >
      <Dashboard dark={dark} setDark={setDark} />
    </ConfigProvider>
  );
}
