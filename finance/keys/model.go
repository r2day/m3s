package keys

import (
	"strings"

	"github.com/open4go/model"
	"github.com/open4go/req5rsp/cst"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	// CollectionNamePrefix 数据库表前缀
	// 可以根据具体业务的需要进行定义
	// 例如: sys_, scm_, customer_, order_ 等
	collectionNamePrefix = "finance_"
	// CollectionNameSuffix 后缀
	// 例如, _log, _config, _flow,
	collectionNameSuffix = "_config"
	// 这个需要用户根据具体业务完成设定
	modelName = "keys"
)

// Model 密钥配置模型
type Model struct {
	// 模型继承
	model.Model `json:"_" bson:"_"`
	// 基本的数据库模型字段，一般情况所有model都应该包含如下字段
	// 创建时（用户上传的数据为空，所以默认可以不传该值)
	ID primitive.ObjectID `json:"id" bson:"_id,omitempty"`

	// Name 密钥名称
	Name string `json:"name" bson:"name,omitempty"`
	// 密钥
	Private string `json:"private" bson:"private,omitempty"`
	// 密钥类型
	Type string `json:"type" bson:"type,omitempty"`
	// 商户配置
	MerchantConf Merchant `json:"merchant_conf" bson:"merchant_conf,omitempty"`
	// Lakala 拉卡拉网关密钥（支持大陆开放平台 v3 及原日本拉卡拉）。不要把密钥放进 Merchant.APIKey。
	Lakala LakalaConf `json:"lakala" bson:"lakala,omitempty"`
	// Enabled 是否启用
	Enabled bool `json:"enabled" bson:"enabled,omitempty"`
	// 支付单位（分/元
	Unit cst.PayUnit `json:"unit" bson:"unit,omitempty"`
}

type Merchant struct {
	// ID 编号
	ID string `json:"merchant_id" bson:"merchant_id,omitempty"`
	// 序列号
	CertSN string `json:"merchant_cert_sn" bson:"merchant_cert_sn,omitempty"`
	// APIKey 微信支付 APIv3 密钥（32 位字符串），不是小程序 AppSecret
	APIKey string `json:"merchant_api_key" bson:"merchant_api_key,omitempty"`
	// AppSecret 小程序 AppSecret，服务端换 token / 用户身份 / 生成小程序码
	AppSecret string `json:"app_secret" bson:"app_secret,omitempty"`
	// Secret 入参别名，不单独落库；保存时写入 AppSecret
	Secret string `json:"secret,omitempty" bson:"-"`
	// AppID 应用id
	AppID string `json:"app_id" bson:"app_id,omitempty"`
	// Callback 回调地址
	Callback string `json:"callback" bson:"callback,omitempty"`
}

// LakalaConf 拉卡拉网关密钥。支持中国大陆开放平台 v3（o.lakala.com）与原日本拉卡拉（pay.lakala-japan.com）。
type LakalaConf struct {
	// 大陆开放平台 v3 参数（o.lakala.com，LKLAPI-SHA256withRSA）
	AppID        string `json:"app_id" bson:"app_id,omitempty"`
	SerialNo     string `json:"serial_no" bson:"serial_no,omitempty"`
	MerchantNo   string `json:"merchant_no" bson:"merchant_no,omitempty"`
	TermNo       string `json:"term_no" bson:"term_no,omitempty"`
	OrgCode      string `json:"org_code" bson:"org_code,omitempty"`
	PrivateKey   string `json:"private_key" bson:"private_key,omitempty"`
	PlatformCert string `json:"platform_cert" bson:"platform_cert,omitempty"`
	AccountType  string `json:"account_type" bson:"account_type,omitempty"`
	TransType    string `json:"trans_type" bson:"trans_type,omitempty"`
	RequestIP    string `json:"request_ip" bson:"request_ip,omitempty"`

	// 通用配置
	Env       string `json:"env" bson:"env,omitempty"` // test | prod
	NotifyURL string `json:"notify_url" bson:"notify_url,omitempty"`
	Redirect  string `json:"redirect" bson:"redirect,omitempty"`
	Currency  string `json:"currency" bson:"currency,omitempty"` // 空则 CNY
	Version   string `json:"version" bson:"version,omitempty"`

	// 兼容原日本拉卡拉（pay.lakala-japan.com）
	PartnerCode    string `json:"partner_code" bson:"partner_code,omitempty"`
	CredentialCode string `json:"credential_code" bson:"credential_code,omitempty"`
}

// IsOpenPlatformV3 判断是否为中国大陆拉卡拉开放平台 v3（o.lakala.com）配置。
func (c LakalaConf) IsOpenPlatformV3() bool {
	return strings.TrimSpace(c.MerchantNo) != "" ||
		strings.TrimSpace(c.SerialNo) != "" ||
		strings.TrimSpace(c.TermNo) != "" ||
		strings.TrimSpace(c.PrivateKey) != "" ||
		strings.EqualFold(strings.TrimSpace(c.Version), "3.0") ||
		strings.EqualFold(strings.TrimSpace(c.Version), "v3")
}

// ResourceName 返回资源名称
func (m *Model) ResourceName() string {
	return modelName
}

// CollectionName 返回表名称
func (m *Model) CollectionName() string {
	return collectionNamePrefix + modelName + collectionNameSuffix
}
