// @copyright   Copyright 2009-2026 渠成极客软件（青岛）有限公司(Qucheng Geek Software (Qingdao) Co., Ltd. www.gitfox.net)
// @license     ZPL(http://zpl.pub/page/zplv12.html) or AGPL(https://www.gnu.org/licenses/agpl-3.0.en.html)

package service

import "github.com/easysoft/gitfox-community/pkg/pipelineauth"

const pipelineAuthPasswordEnvKey = pipelineauth.PasswordEnvKey

func newPipelineAuthPassword() (string, error) {
	return pipelineauth.Generate()
}

func isLegacyPipelineAuthPassword(value string) bool {
	return pipelineauth.IsLegacy(value)
}
