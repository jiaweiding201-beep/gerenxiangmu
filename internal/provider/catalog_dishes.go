package provider

import (
	"fmt"
	"log"

	"gerenxiangmu/internal/entity"

	"gorm.io/gorm"
)

// catalogDish 封装 80 道内置家常菜图的精简配置，统一生成符合 V7 规范的 entity.Dish。
type catalogDish struct {
	Num         int
	Name        string
	Price       float64
	Category    string
	Description string
	Ingredients []entity.Ingredient
	Tags        []string
	Calories    int
}

// buildCatalogDishes 定义“荤素换着搭”80 道家常菜目录（图片对应 /assets/catalog/dish_01.jpg ~ dish_80.jpg）。
// 分类严格收敛在系统现有合法 5 大分类内（主食套餐饭 / 鲜蔬 / 小食），避免破坏 AI 识菜 Schema 与前端筛选契约。
func buildCatalogDishes() []entity.Dish {
	items := []catalogDish{
		// ==================== 01–20 经典硬菜与下饭肉菜 ====================
		{
			Num: 1, Name: "红烧肉", Price: 48.00, Category: "主食套餐饭",
			Description: "肥瘦相间五花肉慢炖收汁，色泽红亮入口即化超下饭",
			Ingredients: []entity.Ingredient{{Name: "五花肉", Amount: "400g"}, {Name: "冰糖", Amount: "20g"}, {Name: "生姜", Amount: "4片"}, {Name: "八角", Amount: "2颗"}, {Name: "料酒", Amount: "2勺"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"经典硬菜", "浓郁下饭", "慢炖"}, Calories: 620,
		},
		{
			Num: 2, Name: "糖醋排骨", Price: 52.00, Category: "主食套餐饭",
			Description: "排骨外焦里嫩裹满琥珀色糖醋汁，点缀白芝麻酸甜开胃",
			Ingredients: []entity.Ingredient{{Name: "猪肋排", Amount: "400g"}, {Name: "冰糖", Amount: "25g"}, {Name: "陈醋", Amount: "3勺"}, {Name: "生抽", Amount: "2勺"}, {Name: "姜片", Amount: "3片"}, {Name: "熟白芝麻", Amount: "适量"}},
			Tags: []string{"酸甜开胃", "老少皆宜", "招牌硬菜"}, Calories: 540,
		},
		{
			Num: 3, Name: "可乐鸡翅", Price: 38.00, Category: "主食套餐饭",
			Description: "鸡中翅煎至金黄后以可乐慢焖收汁，甜香软嫩骨肉易离",
			Ingredients: []entity.Ingredient{{Name: "鸡中翅", Amount: "8个"}, {Name: "可乐", Amount: "250ml"}, {Name: "生姜", Amount: "3片"}, {Name: "生抽", Amount: "2勺"}, {Name: "老抽", Amount: "半勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"甜香嫩滑", "快手家常", "下饭"}, Calories: 480,
		},
		{
			Num: 4, Name: "宫保鸡丁", Price: 32.00, Category: "主食套餐饭",
			Description: "滑嫩鸡丁搭香脆花生米与干辣椒，荔枝酸甜微辣层次分明",
			Ingredients: []entity.Ingredient{{Name: "鸡胸肉", Amount: "250g"}, {Name: "熟花生米", Amount: "50g"}, {Name: "大葱段", Amount: "1根"}, {Name: "干辣椒", Amount: "6个"}, {Name: "花椒", Amount: "1小把"}, {Name: "香醋白糖", Amount: "适量"}, {Name: "生抽", Amount: "1勺"}},
			Tags: []string{"微辣酸甜", "川味经典", "高蛋白"}, Calories: 410,
		},
		{
			Num: 5, Name: "鱼香肉丝", Price: 30.00, Category: "主食套餐饭",
			Description: "嫩滑肉丝配脆爽木耳胡萝卜丝，酸甜咸辣样样齐全超拌饭",
			Ingredients: []entity.Ingredient{{Name: "猪里脊", Amount: "200g"}, {Name: "泡发木耳", Amount: "50g"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "青椒", Amount: "1个"}, {Name: "豆瓣酱", Amount: "1勺"}, {Name: "葱姜蒜", Amount: "适量"}, {Name: "鱼香汁", Amount: "2勺"}},
			Tags: []string{"酸甜微辣", "下饭神器", "家常必点"}, Calories: 390,
		},
		{
			Num: 6, Name: "回锅肉", Price: 38.00, Category: "主食套餐饭",
			Description: "二刀肉煸出灯盏窝卷边，搭豆瓣与蒜苗辣椒酱香扑鼻",
			Ingredients: []entity.Ingredient{{Name: "五花肉", Amount: "250g"}, {Name: "蒜苗", Amount: "100g"}, {Name: "红椒青椒", Amount: "各1个"}, {Name: "郫县豆瓣酱", Amount: "1.5勺"}, {Name: "甜面酱", Amount: "半勺"}, {Name: "姜蒜片", Amount: "适量"}},
			Tags: []string{"川味下饭", "酱香微辣", "经典硬菜"}, Calories: 520,
		},
		{
			Num: 7, Name: "青椒肉丝", Price: 28.00, Category: "主食套餐饭",
			Description: "鲜嫩里脊丝与脆辣青椒大火快炒，清香利落百吃不腻",
			Ingredients: []entity.Ingredient{{Name: "猪里脊", Amount: "180g"}, {Name: "青椒", Amount: "3个"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "淀粉", Amount: "1勺"}, {Name: "料酒", Amount: "1勺"}},
			Tags: []string{"清爽微辣", "快手下饭", "高蛋白"}, Calories: 340,
		},
		{
			Num: 8, Name: "蒜苗炒肉", Price: 30.00, Category: "主食套餐饭",
			Description: "五花肉煸香出油，蒜苗段翠绿爽脆自带浓郁蒜香",
			Ingredients: []entity.Ingredient{{Name: "五花肉", Amount: "200g"}, {Name: "蒜苗", Amount: "200g"}, {Name: "小米辣", Amount: "2个"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "老抽", Amount: "半勺"}},
			Tags: []string{"咸香下饭", "家常热炒", "蒜香浓郁"}, Calories: 420,
		},
		{
			Num: 9, Name: "木须肉", Price: 28.00, Category: "主食套餐饭",
			Description: "金黄鸡蛋、滑嫩肉片与黑木耳黄瓜同炒，色泽明快营养均衡",
			Ingredients: []entity.Ingredient{{Name: "猪里脊", Amount: "150g"}, {Name: "鸡蛋", Amount: "2枚"}, {Name: "泡发木耳", Amount: "60g"}, {Name: "黄瓜", Amount: "半根"}, {Name: "葱花", Amount: "适量"}, {Name: "生抽", Amount: "1勺"}},
			Tags: []string{"营养均衡", "不辣家常", "滑嫩"}, Calories: 350,
		},
		{
			Num: 10, Name: "京酱肉丝", Price: 32.00, Category: "主食套餐饭",
			Description: "甜面酱裹匀滑嫩里脊丝铺在脆嫩葱丝上，酱香咸甜超解馋",
			Ingredients: []entity.Ingredient{{Name: "猪里脊", Amount: "220g"}, {Name: "大葱白", Amount: "2根"}, {Name: "甜面酱", Amount: "2勺"}, {Name: "黄豆酱", Amount: "半勺"}, {Name: "白糖", Amount: "半勺"}, {Name: "蛋清淀粉", Amount: "适量"}},
			Tags: []string{"京味经典", "酱香微甜", "不辣"}, Calories: 400,
		},
		{
			Num: 11, Name: "葱爆牛肉", Price: 48.00, Category: "主食套餐饭",
			Description: "嫩滑牛肉片与大葱段猛火快爆，葱香浓郁肉质鲜嫩多汁",
			Ingredients: []entity.Ingredient{{Name: "牛里脊", Amount: "250g"}, {Name: "大葱", Amount: "2根"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "生抽蚝油", Amount: "2勺"}, {Name: "淀粉", Amount: "1勺"}, {Name: "黑胡椒", Amount: "少许"}},
			Tags: []string{"高蛋白", "猛火快炒", "葱香浓郁"}, Calories: 420,
		},
		{
			Num: 12, Name: "黑椒牛柳", Price: 48.00, Category: "主食套餐饭",
			Description: "厚切牛柳配彩椒猛火爆炒，现磨黑椒香气四溢嫩而不柴",
			Ingredients: []entity.Ingredient{{Name: "牛里脊", Amount: "250g"}, {Name: "红黄青彩椒", Amount: "各半个"}, {Name: "洋葱", Amount: "半个"}, {Name: "黑胡椒碎", Amount: "1勺"}, {Name: "蚝油生抽", Amount: "2勺"}, {Name: "黄油", Amount: "10g"}},
			Tags: []string{"黑椒浓郁", "高蛋白", "下饭"}, Calories: 440,
		},
		{
			Num: 13, Name: "土豆炖牛腩", Price: 56.00, Category: "主食套餐饭",
			Description: "大块牛腩慢炖至软烂脱筋，绵密土豆吸满浓郁肉汤",
			Ingredients: []entity.Ingredient{{Name: "牛腩", Amount: "400g"}, {Name: "土豆", Amount: "2个"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "葱姜八角", Amount: "适量"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "香葱", Amount: "适量"}},
			Tags: []string{"暖胃慢炖", "高蛋白", "浓郁下饭"}, Calories: 520,
		},
		{
			Num: 14, Name: "番茄牛腩", Price: 58.00, Category: "主食套餐饭",
			Description: "熟透沙瓤番茄炖出酸甜浓汤，牛腩酥烂连汤都能拌三碗饭",
			Ingredients: []entity.Ingredient{{Name: "牛腩", Amount: "400g"}, {Name: "熟番茄", Amount: "3个"}, {Name: "番茄膏", Amount: "1勺"}, {Name: "葱姜蒜", Amount: "适量"}, {Name: "冰糖", Amount: "1小块"}, {Name: "生抽", Amount: "1.5勺"}},
			Tags: []string{"酸甜浓汤", "暖胃", "招牌炖菜"}, Calories: 490,
		},
		{
			Num: 15, Name: "板栗烧鸡", Price: 42.00, Category: "主食套餐饭",
			Description: "鸡腿肉鲜嫩入味，粉糯香甜的去壳板栗吸满琥珀酱汁",
			Ingredients: []entity.Ingredient{{Name: "鸡腿肉", Amount: "400g"}, {Name: "去壳板栗", Amount: "180g"}, {Name: "生姜", Amount: "4片"}, {Name: "八角", Amount: "1颗"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"粉糯香甜", "家常硬菜", "温补"}, Calories: 470,
		},
		{
			Num: 16, Name: "黄焖鸡块", Price: 38.00, Category: "主食套餐饭",
			Description: "嫩滑三黄鸡与鲜香菇青红椒焖煮，咸鲜微甜汁浓拌饭绝配",
			Ingredients: []entity.Ingredient{{Name: "鸡腿肉", Amount: "350g"}, {Name: "鲜香菇", Amount: "6朵"}, {Name: "土豆", Amount: "1个"}, {Name: "青红椒", Amount: "各半个"}, {Name: "黄焖酱汁", Amount: "2勺"}, {Name: "姜蒜", Amount: "适量"}},
			Tags: []string{"汁浓下饭", "经典家常", "高蛋白"}, Calories: 460,
		},
		{
			Num: 17, Name: "香菇滑鸡", Price: 36.00, Category: "主食套餐饭",
			Description: "嫩鸡块包裹蚝油香菇鲜汁，清爽不油腻满口菌菇醇香",
			Ingredients: []entity.Ingredient{{Name: "鸡腿肉", Amount: "300g"}, {Name: "香菇", Amount: "8朵"}, {Name: "姜丝", Amount: "适量"}, {Name: "蚝油", Amount: "1.5勺"}, {Name: "生抽", Amount: "1勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"鲜香滑嫩", "不辣", "低脂优选"}, Calories: 360,
		},
		{
			Num: 18, Name: "红烧狮子头", Price: 46.00, Category: "主食套餐饭",
			Description: "手打肉丸软嫩多汁配脆嫩青菜，浓油赤酱饱满圆润超满足",
			Ingredients: []entity.Ingredient{{Name: "三分肥肉馅", Amount: "350g"}, {Name: "马蹄碎", Amount: "50g"}, {Name: "小青菜", Amount: "2棵"}, {Name: "鸡蛋", Amount: "1枚"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "葱姜水", Amount: "适量"}},
			Tags: []string{"宴客硬菜", "软嫩多汁", "不辣"}, Calories: 560,
		},
		{
			Num: 19, Name: "肉末茄子", Price: 28.00, Category: "主食套餐饭",
			Description: "紫茄软糯吸满蒜香肉末咸鲜酱汁，微辣浓香堪称米饭杀手",
			Ingredients: []entity.Ingredient{{Name: "长茄子", Amount: "2根"}, {Name: "猪肉末", Amount: "120g"}, {Name: "大蒜末", Amount: "5瓣"}, {Name: "豆瓣酱", Amount: "1勺"}, {Name: "生抽蚝油", Amount: "2勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"下饭神器", "软糯入味", "家常热炒"}, Calories: 350,
		},
		{
			Num: 20, Name: "梅菜扣肉", Price: 52.00, Category: "主食套餐饭",
			Description: "五花肉蒸至肥而不腻入口即化，咸香梅干菜饱吸肉脂精华",
			Ingredients: []entity.Ingredient{{Name: "带皮五花肉", Amount: "400g"}, {Name: "梅干菜", Amount: "120g"}, {Name: "南乳汁", Amount: "1勺"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "冰糖", Amount: "15g"}, {Name: "葱姜八角", Amount: "适量"}},
			Tags: []string{"传统硬菜", "肥而不腻", "超下饭"}, Calories: 640,
		},

		// ==================== 21–40 鲜鱼海虾蛋类与家常小炒 ====================
		{
			Num: 21, Name: "清蒸鲈鱼", Price: 58.00, Category: "主食套餐饭",
			Description: "鲜活鲈鱼清蒸保留蒜瓣鱼肉原鲜，热油激出葱姜丝豉油香",
			Ingredients: []entity.Ingredient{{Name: "鲜鲈鱼", Amount: "1条约500g"}, {Name: "葱姜丝", Amount: "适量"}, {Name: "红椒丝", Amount: "少许"}, {Name: "蒸鱼豉油", Amount: "2.5勺"}, {Name: "料酒", Amount: "1勺"}},
			Tags: []string{"高蛋白低脂", "原汁原味", "清淡鲜美"}, Calories: 280,
		},
		{
			Num: 22, Name: "红烧带鱼", Price: 42.00, Category: "主食套餐饭",
			Description: "带鱼两面煎至金黄微酥，红烧焖入咸鲜葱姜味越嚼越香",
			Ingredients: []entity.Ingredient{{Name: "带鱼段", Amount: "400g"}, {Name: "葱姜蒜", Amount: "适量"}, {Name: "料酒", Amount: "2勺"}, {Name: "生抽老抽", Amount: "2勺"}, {Name: "米醋", Amount: "1勺"}, {Name: "白糖", Amount: "半勺"}},
			Tags: []string{"咸鲜下饭", "经典海味", "酥香"}, Calories: 390,
		},
		{
			Num: 23, Name: "糖醋鲤鱼", Price: 58.00, Category: "主食套餐饭",
			Description: "打花刀酥炸至金黄挺翘，浇上亮红糖醋芡汁外酥里嫩",
			Ingredients: []entity.Ingredient{{Name: "鲤鱼", Amount: "1条约600g"}, {Name: "番茄酱", Amount: "3勺"}, {Name: "白糖", Amount: "2.5勺"}, {Name: "白醋", Amount: "2勺"}, {Name: "淀粉面粉", Amount: "适量"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"酸甜酥脆", "宴客硬菜", "经典鲁菜"}, Calories: 520,
		},
		{
			Num: 24, Name: "香煎鲫鱼", Price: 36.00, Category: "主食套餐饭",
			Description: "鱼皮煎至焦香微脆肉质细嫩，点缀葱花豉油简单又鲜美",
			Ingredients: []entity.Ingredient{{Name: "鲫鱼", Amount: "1条约350g"}, {Name: "生姜", Amount: "4片"}, {Name: "小葱", Amount: "2根"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "料酒", Amount: "1勺"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"焦香细嫩", "家常鲜鱼", "高蛋白"}, Calories: 310,
		},
		{
			Num: 25, Name: "蒜蓉粉丝虾", Price: 54.00, Category: "主食套餐饭",
			Description: "开背鲜虾铺在泡软龙口粉丝上，金蒜小米辣浇汁蒸出满盘鲜甜",
			Ingredients: []entity.Ingredient{{Name: "鲜大虾", Amount: "10只"}, {Name: "龙口粉丝", Amount: "1把"}, {Name: "大蒜", Amount: "1头"}, {Name: "小米辣", Amount: "2个"}, {Name: "蒸鱼豉油", Amount: "2勺"}, {Name: "葱花", Amount: "适量"}},
			Tags: []string{"蒜香鲜甜", "宴客招牌", "高蛋白"}, Calories: 360,
		},
		{
			Num: 26, Name: "油焖大虾", Price: 56.00, Category: "主食套餐饭",
			Description: "大虾煎出浓郁橙红虾油，咸甜酱汁紧裹虾壳吮指回味",
			Ingredients: []entity.Ingredient{{Name: "鲜大虾", Amount: "350g"}, {Name: "葱姜蒜", Amount: "适量"}, {Name: "番茄酱", Amount: "1.5勺"}, {Name: "白糖", Amount: "1勺"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "料酒", Amount: "1勺"}},
			Tags: []string{"咸甜鲜香", "吮指硬菜", "高蛋白"}, Calories: 380,
		},
		{
			Num: 27, Name: "白灼虾", Price: 48.00, Category: "主食套餐饭",
			Description: "清水姜葱快灼保留鲜虾Q弹清甜，配蒜蓉小米辣蘸汁零负担",
			Ingredients: []entity.Ingredient{{Name: "鲜活基围虾", Amount: "350g"}, {Name: "生姜", Amount: "3片"}, {Name: "料酒", Amount: "1勺"}, {Name: "蒜末小米辣", Amount: "适量"}, {Name: "生抽", Amount: "2勺"}},
			Tags: []string{"低脂高蛋白", "原鲜清甜", "减脂优选"}, Calories: 230,
		},
		{
			Num: 28, Name: "西兰花虾仁", Price: 36.00, Category: "鲜蔬",
			Description: "脆嫩西兰花与Q弹虾仁胡萝卜清炒，色泽清爽轻卡高蛋白",
			Ingredients: []entity.Ingredient{{Name: "鲜虾仁", Amount: "180g"}, {Name: "西兰花", Amount: "250g"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "食盐", Amount: "少许"}, {Name: "水淀粉", Amount: "少许"}},
			Tags: []string{"低卡高蛋白", "减脂优选", "清淡爽脆"}, Calories: 240,
		},
		{
			Num: 29, Name: "黄瓜炒虾仁", Price: 34.00, Category: "鲜蔬",
			Description: "脆瓜片与粉嫩虾仁快炒勾薄芡，清甜爽口特别适合夏天",
			Ingredients: []entity.Ingredient{{Name: "鲜虾仁", Amount: "160g"}, {Name: "黄瓜", Amount: "1根"}, {Name: "红椒", Amount: "半个"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "料酒", Amount: "1勺"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"清爽低脂", "高蛋白", "不辣"}, Calories: 210,
		},
		{
			Num: 30, Name: "虾仁蒸蛋", Price: 26.00, Category: "小食",
			Description: "嫩如布丁的鸡蛋羹卧着粉嫩虾仁，滴上生抽香油温润顺滑",
			Ingredients: []entity.Ingredient{{Name: "鸡蛋", Amount: "2枚"}, {Name: "鲜虾仁", Amount: "8只"}, {Name: "温开水", Amount: "约200ml"}, {Name: "蒸鱼豉油", Amount: "1勺"}, {Name: "葱花", Amount: "少许"}, {Name: "香油", Amount: "几滴"}},
			Tags: []string{"嫩滑易消化", "高蛋白", "老少皆宜"}, Calories: 220,
		},
		{
			Num: 31, Name: "番茄炒蛋", Price: 22.00, Category: "鲜蔬",
			Description: "沙瓤番茄炒出浓郁酸甜红汁，裹满蓬松嫩蛋百搭下饭",
			Ingredients: []entity.Ingredient{{Name: "熟番茄", Amount: "2个"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "小葱", Amount: "2根"}, {Name: "白糖", Amount: "半勺"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"国民家常", "酸甜开胃", "快手菜"}, Calories: 290,
		},
		{
			Num: 32, Name: "韭菜炒蛋", Price: 20.00, Category: "鲜蔬",
			Description: "春韭鲜香搭蓬松金黄炒蛋，大火快炒清香十足超接地气",
			Ingredients: []entity.Ingredient{{Name: "鲜韭菜", Amount: "150g"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1.5勺"}},
			Tags: []string{"家常快手", "清香下饭", "高纤维"}, Calories: 260,
		},
		{
			Num: 33, Name: "黄瓜炒蛋", Price: 20.00, Category: "鲜蔬",
			Description: "脆嫩黄瓜片配滑嫩炒蛋，少油清爽色泽清新零负担",
			Ingredients: []entity.Ingredient{{Name: "黄瓜", Amount: "1根"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"清淡低脂", "快手家常", "爽口"}, Calories: 230,
		},
		{
			Num: 34, Name: "木耳炒蛋", Price: 22.00, Category: "鲜蔬",
			Description: "脆爽黑木耳与滑嫩鸡蛋红椒快炒，黑白金红颜值营养兼备",
			Ingredients: []entity.Ingredient{{Name: "泡发木耳", Amount: "100g"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "红椒", Amount: "半个"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "生抽", Amount: "半勺"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"营养均衡", "清爽家常", "高纤维"}, Calories: 245,
		},
		{
			Num: 35, Name: "苦瓜炒蛋", Price: 22.00, Category: "鲜蔬",
			Description: "薄切苦瓜去瓢焯水减少苦涩，与嫩蛋同炒清火回甘超爽口",
			Ingredients: []entity.Ingredient{{Name: "苦瓜", Amount: "1根"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"清热解腻", "低卡健康", "家常菜"}, Calories: 215,
		},
		{
			Num: 36, Name: "香椿炒蛋", Price: 28.00, Category: "鲜蔬",
			Description: "时令嫩香椿芽焯水切碎裹蛋液煎炒，独有山野清香春意满满",
			Ingredients: []entity.Ingredient{{Name: "鲜香椿芽", Amount: "100g"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1.5勺"}},
			Tags: []string{"时令限定", "清香扑鼻", "快手菜"}, Calories: 250,
		},
		{
			Num: 37, Name: "鸡蛋抱豆腐", Price: 24.00, Category: "鲜蔬",
			Description: "软嫩内酯豆腐浸满鲜香酱汁与滑蛋，入口绵滑拌饭一绝",
			Ingredients: []entity.Ingredient{{Name: "嫩豆腐", Amount: "1盒约300g"}, {Name: "鸡蛋", Amount: "2枚"}, {Name: "小葱花", Amount: "适量"}, {Name: "生抽", Amount: "1勺"}, {Name: "蚝油", Amount: "1勺"}, {Name: "淀粉", Amount: "少许"}},
			Tags: []string{"嫩滑下饭", "高蛋白", "老少皆宜"}, Calories: 280,
		},
		{
			Num: 38, Name: "蛤蜊蒸蛋", Price: 28.00, Category: "小食",
			Description: "吐沙花蛤鲜汤融入鸡蛋羹蒸制，嫩滑鲜甜一口喝下大海味道",
			Ingredients: []entity.Ingredient{{Name: "花蛤", Amount: "200g"}, {Name: "鸡蛋", Amount: "2枚"}, {Name: "葱花", Amount: "适量"}, {Name: "生姜", Amount: "2片"}, {Name: "蒸鱼豉油", Amount: "1勺"}, {Name: "香油", Amount: "几滴"}},
			Tags: []string{"鲜美滑嫩", "低脂", "暖胃小食"}, Calories: 210,
		},
		{
			Num: 39, Name: "韭菜炒鱿鱼", Price: 38.00, Category: "主食套餐饭",
			Description: "鲜嫩Q弹鱿鱼圈搭脆香韭菜与小米辣，大火快炒鲜辣够味",
			Ingredients: []entity.Ingredient{{Name: "鲜鱿鱼", Amount: "250g"}, {Name: "韭菜", Amount: "120g"}, {Name: "小米辣", Amount: "2个"}, {Name: "姜蒜", Amount: "适量"}, {Name: "生抽蚝油", Amount: "1.5勺"}, {Name: "料酒", Amount: "1勺"}},
			Tags: []string{"鲜辣弹牙", "下饭下酒", "高蛋白"}, Calories: 295,
		},
		{
			Num: 40, Name: "蒜苔炒腊肉", Price: 38.00, Category: "主食套餐饭",
			Description: "农家熏香腊肉切片煸出透亮油脂，搭脆甜蒜苔咸香扑鼻",
			Ingredients: []entity.Ingredient{{Name: "广式或烟熏腊肉", Amount: "180g"}, {Name: "蒜苔", Amount: "200g"}, {Name: "小米辣", Amount: "2个"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "生抽", Amount: "1勺"}},
			Tags: []string{"咸香下饭", "农家风味", "快手热炒"}, Calories: 450,
		},

		// ==================== 41–60 豆腐招牌与家常鲜蔬 ====================
		{
			Num: 41, Name: "麻婆豆腐", Price: 24.00, Category: "鲜蔬",
			Description: "嫩豆腐浸在麻辣鲜香红油肉末芡汁里，烫滑过瘾米饭杀手",
			Ingredients: []entity.Ingredient{{Name: "嫩豆腐", Amount: "1块约350g"}, {Name: "牛肉或猪肉末", Amount: "80g"}, {Name: "郫县豆瓣酱", Amount: "1.5勺"}, {Name: "花椒粉", Amount: "半勺"}, {Name: "葱姜蒜", Amount: "适量"}, {Name: "水淀粉", Amount: "适量"}},
			Tags: []string{"麻辣鲜香", "川菜经典", "下饭神器"}, Calories: 320,
		},
		{
			Num: 42, Name: "家常豆腐", Price: 24.00, Category: "鲜蔬",
			Description: "三角老豆腐煎至微黄，配木耳青红椒红烧入味外韧里嫩",
			Ingredients: []entity.Ingredient{{Name: "北豆腐", Amount: "350g"}, {Name: "泡发木耳", Amount: "50g"}, {Name: "青红椒", Amount: "各半个"}, {Name: "豆瓣酱", Amount: "1勺"}, {Name: "生抽蚝油", Amount: "1.5勺"}, {Name: "葱蒜", Amount: "适量"}},
			Tags: []string{"外韧里嫩", "咸香微辣", "高蛋白"}, Calories: 300,
		},
		{
			Num: 43, Name: "香菇烧豆腐", Price: 24.00, Category: "鲜蔬",
			Description: "煎香豆腐块吸饱浓厚鲜香菇素蚝油汁，豆香菌香相得益彰",
			Ingredients: []entity.Ingredient{{Name: "老豆腐", Amount: "300g"}, {Name: "鲜香菇", Amount: "6朵"}, {Name: "葱花", Amount: "适量"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "蚝油", Amount: "1勺"}, {Name: "淀粉", Amount: "少许"}},
			Tags: []string{"鲜香下饭", "植物蛋白", "素食友好"}, Calories: 260,
		},
		{
			Num: 44, Name: "小葱拌豆腐", Price: 16.00, Category: "小食",
			Description: "一清二白冰凉嫩豆腐淋香油撒葱花，清爽开胃经典佐餐小菜",
			Ingredients: []entity.Ingredient{{Name: "内酯豆腐", Amount: "1盒约300g"}, {Name: "小香葱", Amount: "3根"}, {Name: "香油", Amount: "1勺"}, {Name: "食盐", Amount: "少许"}, {Name: "生抽", Amount: "半勺"}},
			Tags: []string{"清爽开胃", "凉拌小菜", "低卡"}, Calories: 150,
		},
		{
			Num: 45, Name: "白菜炖豆腐", Price: 22.00, Category: "鲜蔬",
			Description: "清甜大白菜与嫩豆腐同炖出暖心鲜汤，少油温润秋冬首选",
			Ingredients: []entity.Ingredient{{Name: "大白菜", Amount: "300g"}, {Name: "嫩豆腐", Amount: "250g"}, {Name: "生姜", Amount: "2片"}, {Name: "小葱", Amount: "1根"}, {Name: "食盐", Amount: "适量"}, {Name: "胡椒粉", Amount: "少许"}},
			Tags: []string{"暖胃清淡", "低卡健康", "素食友好"}, Calories: 185,
		},
		{
			Num: 46, Name: "干锅花菜", Price: 26.00, Category: "鲜蔬",
			Description: "散花有机花菜煸至微焦脆爽，搭五花肉片干辣椒锅气十足",
			Ingredients: []entity.Ingredient{{Name: "有机花菜", Amount: "350g"}, {Name: "五花肉片", Amount: "60g"}, {Name: "干辣椒", Amount: "5个"}, {Name: "大蒜片", Amount: "4瓣"}, {Name: "生抽蚝油", Amount: "1.5勺"}, {Name: "蒜苗段", Amount: "适量"}},
			Tags: []string{"焦香微辣", "锅气十足", "下饭"}, Calories: 290,
		},
		{
			Num: 47, Name: "蒜蓉西兰花", Price: 22.00, Category: "鲜蔬",
			Description: "翠绿西兰花焯水后蒜蓉快炒锁住脆嫩，清爽高纤减脂必备",
			Ingredients: []entity.Ingredient{{Name: "西兰花", Amount: "350g"}, {Name: "大蒜", Amount: "5瓣"}, {Name: "食盐", Amount: "少许"}, {Name: "蚝油", Amount: "半勺"}, {Name: "水淀粉", Amount: "少许"}},
			Tags: []string{"减脂优选", "高膳食纤维", "清淡蒜香"}, Calories: 145,
		},
		{
			Num: 48, Name: "清炒菜心", Price: 20.00, Category: "鲜蔬",
			Description: "广东鲜嫩菜心旺火蒜香快炒，油亮翠绿清甜脆嫩",
			Ingredients: []entity.Ingredient{{Name: "菜心", Amount: "350g"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"脆嫩清甜", "低卡时蔬", "素食友好"}, Calories: 120,
		},
		{
			Num: 49, Name: "蒜蓉油麦菜", Price: 18.00, Category: "鲜蔬",
			Description: "爽脆油麦菜裹满金蒜香气，大火断生清脆解腻超快手",
			Ingredients: []entity.Ingredient{{Name: "油麦菜", Amount: "300g"}, {Name: "大蒜", Amount: "5瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"爽脆解腻", "蒜香浓郁", "低卡"}, Calories: 130,
		},
		{
			Num: 50, Name: "蚝油生菜", Price: 18.00, Category: "鲜蔬",
			Description: "脆嫩生菜快速焯烫后淋蒜蓉蚝油汁，翠绿爽口咸鲜适中",
			Ingredients: []entity.Ingredient{{Name: "生菜", Amount: "300g"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "蚝油", Amount: "1.5勺"}, {Name: "生抽", Amount: "半勺"}, {Name: "淀粉", Amount: "少许"}},
			Tags: []string{"清脆爽口", "少油轻卡", "素食友好"}, Calories: 135,
		},
		{
			Num: 51, Name: "手撕包菜", Price: 20.00, Category: "鲜蔬",
			Description: "手撕高山包菜配蒜片干辣椒猛火爆香，锅气清甜爽脆",
			Ingredients: []entity.Ingredient{{Name: "包菜", Amount: "350g"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "干辣椒", Amount: "3个"}, {Name: "花椒", Amount: "少许"}, {Name: "陈醋", Amount: "1勺"}, {Name: "生抽", Amount: "1勺"}},
			Tags: []string{"清脆微辣", "锅气下饭", "高纤维"}, Calories: 180,
		},
		{
			Num: 52, Name: "酸辣土豆丝", Price: 18.00, Category: "鲜蔬",
			Description: "细切土豆丝洗去淀粉快炒至脆生，米醋红椒激出爽口酸辣",
			Ingredients: []entity.Ingredient{{Name: "土豆", Amount: "2个"}, {Name: "干辣椒或红椒", Amount: "适量"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "米醋", Amount: "2勺"}, {Name: "食盐", Amount: "适量"}, {Name: "葱花", Amount: "少许"}},
			Tags: []string{"酸辣脆爽", "国民下饭", "素食友好"}, Calories: 210,
		},
		{
			Num: 53, Name: "青椒土豆片", Price: 18.00, Category: "鲜蔬",
			Description: "薄切土豆片边缘微焦粉脆相间，与清香青椒蒜片家常爆炒",
			Ingredients: []entity.Ingredient{{Name: "土豆", Amount: "2个"}, {Name: "青椒", Amount: "1个"}, {Name: "红椒", Amount: "半个"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "生抽", Amount: "1勺"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"咸香家常", "微焦软糯", "素食友好"}, Calories: 220,
		},
		{
			Num: 54, Name: "干煸四季豆", Price: 24.00, Category: "鲜蔬",
			Description: "四季豆煸至起皱虎皮焦香，拌蒜末干辣椒芽菜咸香微麻",
			Ingredients: []entity.Ingredient{{Name: "四季豆", Amount: "300g"}, {Name: "碎米芽菜或肉末", Amount: "40g"}, {Name: "干辣椒", Amount: "5个"}, {Name: "花椒", Amount: "1小撮"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "生抽", Amount: "1勺"}},
			Tags: []string{"焦香微辣", "川味家常", "下饭"}, Calories: 260,
		},
		{
			Num: 55, Name: "西红柿烧茄子", Price: 22.00, Category: "鲜蔬",
			Description: "沙瓤番茄汁沁入软糯茄块，酸甜多汁不腻不辣超拌饭",
			Ingredients: []entity.Ingredient{{Name: "紫皮茄子", Amount: "2根"}, {Name: "熟番茄", Amount: "2个"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "葱花", Amount: "适量"}, {Name: "生抽", Amount: "1勺"}, {Name: "白糖", Amount: "半勺"}},
			Tags: []string{"酸甜软糯", "不辣下饭", "素食友好"}, Calories: 230,
		},
		{
			Num: 56, Name: "地三鲜", Price: 24.00, Category: "鲜蔬",
			Description: "茄子土豆青椒过油后裹上蒜香浓汁，软糯清香东北经典",
			Ingredients: []entity.Ingredient{{Name: "茄子", Amount: "1根"}, {Name: "土豆", Amount: "1个"}, {Name: "青椒", Amount: "1个"}, {Name: "大蒜", Amount: "5瓣"}, {Name: "生抽蚝油", Amount: "2勺"}, {Name: "水淀粉", Amount: "适量"}},
			Tags: []string{"东北经典", "咸香下饭", "软糯"}, Calories: 360,
		},
		{
			Num: 57, Name: "蒜蓉蒸茄子", Price: 22.00, Category: "鲜蔬",
			Description: "整条紫茄蒸软撕开铺满金蒜小米辣豉油汁，少油清甜鲜辣",
			Ingredients: []entity.Ingredient{{Name: "长茄子", Amount: "2根"}, {Name: "大蒜", Amount: "6瓣"}, {Name: "小米辣", Amount: "2个"}, {Name: "葱花", Amount: "适量"}, {Name: "蒸鱼豉油", Amount: "2勺"}, {Name: "蚝油", Amount: "半勺"}},
			Tags: []string{"少油轻卡", "蒜香鲜辣", "蒸菜"}, Calories: 175,
		},
		{
			Num: 58, Name: "香菇青菜", Price: 20.00, Category: "鲜蔬",
			Description: "十字花刀香菇饱吸鲜味汁搭脆嫩上海青，清爽配色高颜值",
			Ingredients: []entity.Ingredient{{Name: "上海青", Amount: "250g"}, {Name: "鲜香菇", Amount: "6朵"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "蚝油", Amount: "1勺"}, {Name: "生抽", Amount: "半勺"}, {Name: "淀粉", Amount: "少许"}},
			Tags: []string{"清淡鲜香", "少油轻卡", "素食友好"}, Calories: 140,
		},
		{
			Num: 59, Name: "清炒莴笋", Price: 20.00, Category: "鲜蔬",
			Description: "嫩绿莴笋丝搭胡萝卜丝快炒，脆爽清甜口口带着春草香",
			Ingredients: []entity.Ingredient{{Name: "莴笋", Amount: "1根"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"脆爽清甜", "低卡健康", "素食友好"}, Calories: 125,
		},
		{
			Num: 60, Name: "清炒荷兰豆", Price: 22.00, Category: "鲜蔬",
			Description: "去筋荷兰豆与蒜粒猛火快炒，翠绿清脆回甘解腻",
			Ingredients: []entity.Ingredient{{Name: "荷兰豆", Amount: "250g"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"清甜爽脆", "低卡高纤", "素食友好"}, Calories: 130,
		},

		// ==================== 61–80 时蔬小炒与清爽凉拌小菜 ====================
		{
			Num: 61, Name: "清炒小白菜", Price: 16.00, Category: "鲜蔬",
			Description: "嫩株小白菜蒜片快炒断生，清甜多汁简单健康家常必备",
			Ingredients: []entity.Ingredient{{Name: "小白菜", Amount: "300g"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"清淡低卡", "快手时蔬", "素食友好"}, Calories: 115,
		},
		{
			Num: 62, Name: "白灼秋葵", Price: 20.00, Category: "鲜蔬",
			Description: "嫩绿秋葵焯水切段摆盘，浇蒜末小米辣豉油汁清爽又润喉",
			Ingredients: []entity.Ingredient{{Name: "秋葵", Amount: "250g"}, {Name: "大蒜", Amount: "4瓣"}, {Name: "小米辣", Amount: "2个"}, {Name: "蒸鱼豉油", Amount: "2勺"}, {Name: "食用油", Amount: "少许"}},
			Tags: []string{"低卡轻食", "高纤维", "清爽蒜香"}, Calories: 120,
		},
		{
			Num: 63, Name: "蒜蓉菠菜", Price: 18.00, Category: "鲜蔬",
			Description: "菠菜焯水去草酸后蒜末旺火快炒，软嫩鲜绿补铁又轻盈",
			Ingredients: []entity.Ingredient{{Name: "菠菜", Amount: "300g"}, {Name: "大蒜", Amount: "5瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "蚝油", Amount: "半勺"}},
			Tags: []string{"营养补铁", "蒜香低卡", "素食友好"}, Calories: 125,
		},
		{
			Num: 64, Name: "蒜香空心菜", Price: 18.00, Category: "鲜蔬",
			Description: "脆嫩空心菜梗配红椒蒜末猛火爆炒，翠绿爽口夏季必吃",
			Ingredients: []entity.Ingredient{{Name: "空心菜", Amount: "300g"}, {Name: "大蒜", Amount: "5瓣"}, {Name: "小米辣", Amount: "1个"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"爽脆蒜香", "夏季时蔬", "快手菜"}, Calories: 130,
		},
		{
			Num: 65, Name: "蒜苔炒香干", Price: 22.00, Category: "鲜蔬",
			Description: "五香豆干切条煸香，搭脆甜蒜苔与小米辣咸香嚼劲十足",
			Ingredients: []entity.Ingredient{{Name: "五香香干", Amount: "200g"}, {Name: "蒜苔", Amount: "180g"}, {Name: "小米辣", Amount: "2个"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "蚝油", Amount: "半勺"}},
			Tags: []string{"咸香下饭", "植物蛋白", "微辣"}, Calories: 255,
		},
		{
			Num: 66, Name: "芹菜炒百合", Price: 24.00, Category: "鲜蔬",
			Description: "脆嫩西芹段配粉甜鲜百合枸杞快炒，清雅润肺素雅高级",
			Ingredients: []entity.Ingredient{{Name: "西芹", Amount: "250g"}, {Name: "鲜百合", Amount: "80g"}, {Name: "枸杞", Amount: "10粒"}, {Name: "食盐", Amount: "少许"}, {Name: "水淀粉", Amount: "少许"}},
			Tags: []string{"清雅爽脆", "润燥健康", "低卡"}, Calories: 145,
		},
		{
			Num: 67, Name: "荷塘小炒", Price: 26.00, Category: "鲜蔬",
			Description: "莲藕荷兰豆黑木耳胡萝卜荟萃一盘，五彩脆爽清爽解腻",
			Ingredients: []entity.Ingredient{{Name: "莲藕", Amount: "150g"}, {Name: "荷兰豆", Amount: "100g"}, {Name: "泡发木耳", Amount: "50g"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"五彩素炒", "爽脆解腻", "高纤维"}, Calories: 165,
		},
		{
			Num: 68, Name: "清炒山药", Price: 22.00, Category: "鲜蔬",
			Description: "斜切铁棍山药配青红椒片快炒，清脆微甜温润养胃",
			Ingredients: []entity.Ingredient{{Name: "山药", Amount: "250g"}, {Name: "红椒", Amount: "半个"}, {Name: "葱段", Amount: "适量"}, {Name: "白醋", Amount: "少许"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"温润养胃", "脆爽低脂", "素食友好"}, Calories: 155,
		},
		{
			Num: 69, Name: "醋溜藕片", Price: 20.00, Category: "鲜蔬",
			Description: "脆嫩藕片猛火快炒烹入香醋红椒，酸脆开胃越吃越爽口",
			Ingredients: []entity.Ingredient{{Name: "脆莲藕", Amount: "300g"}, {Name: "小米辣", Amount: "2个"}, {Name: "葱花", Amount: "适量"}, {Name: "香醋", Amount: "2勺"}, {Name: "白糖", Amount: "半勺"}, {Name: "生抽", Amount: "半勺"}},
			Tags: []string{"酸甜脆爽", "开胃解腻", "素食友好"}, Calories: 160,
		},
		{
			Num: 70, Name: "酸辣藕丁", Price: 22.00, Category: "鲜蔬",
			Description: "爽脆藕丁裹匀酸辣微麻酱汁，颗颗入味特别适合拌饭佐粥",
			Ingredients: []entity.Ingredient{{Name: "脆莲藕", Amount: "300g"}, {Name: "干辣椒", Amount: "4个"}, {Name: "花椒", Amount: "少许"}, {Name: "陈醋", Amount: "2勺"}, {Name: "生抽", Amount: "1勺"}, {Name: "葱蒜", Amount: "适量"}},
			Tags: []string{"酸辣爽脆", "下饭开胃", "素食友好"}, Calories: 175,
		},
		{
			Num: 71, Name: "素炒三丝", Price: 18.00, Category: "鲜蔬",
			Description: "土豆胡萝卜青椒细丝清脆同炒，简单家常色香味俱全",
			Ingredients: []entity.Ingredient{{Name: "土豆", Amount: "1个"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "青椒", Amount: "1个"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "香醋", Amount: "半勺"}},
			Tags: []string{"清脆家常", "低卡轻食", "素食友好"}, Calories: 165,
		},
		{
			Num: 72, Name: "丝瓜炒蛋", Price: 22.00, Category: "鲜蔬",
			Description: "清甜丝瓜炒出碧绿鲜汤配嫩黄蛋花，软滑鲜甜特别下饭",
			Ingredients: []entity.Ingredient{{Name: "嫩丝瓜", Amount: "1根"}, {Name: "鸡蛋", Amount: "3枚"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "食盐", Amount: "适量"}, {Name: "食用油", Amount: "1勺"}},
			Tags: []string{"清甜滑嫩", "夏季家常", "老少皆宜"}, Calories: 225,
		},
		{
			Num: 73, Name: "冬瓜烧虾米", Price: 22.00, Category: "鲜蔬",
			Description: "冬瓜块烧至晶莹软烂吸饱海米鲜香，清淡利湿夏日好菜",
			Ingredients: []entity.Ingredient{{Name: "冬瓜", Amount: "400g"}, {Name: "海米虾皮", Amount: "20g"}, {Name: "生姜", Amount: "2片"}, {Name: "葱花", Amount: "适量"}, {Name: "生抽", Amount: "1勺"}, {Name: "食盐", Amount: "少许"}},
			Tags: []string{"清淡鲜美", "低卡利湿", "软烂"}, Calories: 135,
		},
		{
			Num: 74, Name: "韭菜炒豆芽", Price: 16.00, Category: "鲜蔬",
			Description: "脆嫩黄绿豆芽与清香韭菜快火同炒，爽口解腻百搭家常",
			Ingredients: []entity.Ingredient{{Name: "豆芽", Amount: "250g"}, {Name: "韭菜", Amount: "80g"}, {Name: "大蒜", Amount: "2瓣"}, {Name: "白醋", Amount: "少许"}, {Name: "食盐", Amount: "适量"}},
			Tags: []string{"爽脆解腻", "超快手", "低卡"}, Calories: 120,
		},
		{
			Num: 75, Name: "蚝油杏鲍菇", Price: 24.00, Category: "鲜蔬",
			Description: "厚切杏鲍菇煎出金边焦香，拌青红椒蚝油汁鲜韧如肉",
			Ingredients: []entity.Ingredient{{Name: "杏鲍菇", Amount: "2根"}, {Name: "青红椒", Amount: "各半个"}, {Name: "大蒜", Amount: "3瓣"}, {Name: "蚝油", Amount: "1.5勺"}, {Name: "生抽老抽", Amount: "1勺"}, {Name: "白糖", Amount: "少许"}},
			Tags: []string{"鲜嫩Q弹", "下饭素菜", "低脂"}, Calories: 185,
		},
		{
			Num: 76, Name: "凉拌黄瓜", Price: 16.00, Category: "小食",
			Description: "拍裂脆瓜裹蒜末香醋小米辣红油，咔嚓爽脆开胃第一名",
			Ingredients: []entity.Ingredient{{Name: "旱黄瓜", Amount: "2根"}, {Name: "大蒜末", Amount: "4瓣"}, {Name: "小米辣", Amount: "2个"}, {Name: "陈醋", Amount: "2勺"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "香油", Amount: "1勺"}},
			Tags: []string{"凉拌开胃", "爽脆解腻", "低卡"}, Calories: 120,
		},
		{
			Num: 77, Name: "凉拌木耳", Price: 18.00, Category: "小食",
			Description: "黑木耳焯水冰镇脆弹无比，配香菜蒜末酸辣汁清爽解腻",
			Ingredients: []entity.Ingredient{{Name: "泡发黑木耳", Amount: "200g"}, {Name: "香菜", Amount: "2根"}, {Name: "大蒜末", Amount: "4瓣"}, {Name: "小米辣", Amount: "2个"}, {Name: "香醋生抽", Amount: "各1.5勺"}, {Name: "香油", Amount: "1勺"}},
			Tags: []string{"凉拌开胃", "高膳食纤维", "低卡"}, Calories: 130,
		},
		{
			Num: 78, Name: "凉拌海带丝", Price: 16.00, Category: "小食",
			Description: "滑韧海带丝拌酸辣蒜蓉熟白芝麻，清爽开胃佐餐绝佳",
			Ingredients: []entity.Ingredient{{Name: "海带丝", Amount: "250g"}, {Name: "大蒜末", Amount: "4瓣"}, {Name: "小米辣", Amount: "2个"}, {Name: "陈醋", Amount: "2勺"}, {Name: "生抽", Amount: "1.5勺"}, {Name: "熟白芝麻", Amount: "适量"}},
			Tags: []string{"酸辣爽口", "凉拌小菜", "低卡高纤"}, Calories: 125,
		},
		{
			Num: 79, Name: "凉拌三丝", Price: 16.00, Category: "小食",
			Description: "黄瓜胡萝卜豆腐皮切匀细丝，香油蒜汁拌匀清新爽利",
			Ingredients: []entity.Ingredient{{Name: "豆腐皮", Amount: "1张"}, {Name: "黄瓜", Amount: "半根"}, {Name: "胡萝卜", Amount: "半根"}, {Name: "蒜末", Amount: "3瓣"}, {Name: "香醋生抽", Amount: "各1勺"}, {Name: "香油", Amount: "1勺"}},
			Tags: []string{"清爽凉拌", "营养均衡", "开胃小菜"}, Calories: 165,
		},
		{
			Num: 80, Name: "虎皮青椒", Price: 20.00, Category: "小食",
			Description: "青椒干焙出焦香起皱虎皮，淋蒜蓉酸甜豉油汁柔韧开胃",
			Ingredients: []entity.Ingredient{{Name: "螺丝椒或青椒", Amount: "300g"}, {Name: "大蒜末", Amount: "5瓣"}, {Name: "生抽", Amount: "2勺"}, {Name: "香醋", Amount: "1.5勺"}, {Name: "白糖", Amount: "1勺"}, {Name: "蚝油", Amount: "半勺"}},
			Tags: []string{"虎皮焦香", "微辣开胃", "下饭小菜"}, Calories: 160,
		},
	}

	dishes := make([]entity.Dish, 0, len(items))
	for _, it := range items {
		d := entity.Dish{
			Name:        it.Name,
			Price:       it.Price,
			ImageURL:    fmt.Sprintf("/assets/catalog/dish_%02d.jpg", it.Num),
			Category:    it.Category,
			Description: it.Description,
			Ingredients: it.Ingredients,
			Tags:        it.Tags,
			Calories:    it.Calories,
			IsDefault:   true,
			UserID:      0,
		}
		d.SerializeMeta() // 编码配料与标签 JSON，供入库及 V7 冰箱食材反查消费
		dishes = append(dishes, d)
	}
	return dishes
}

// seedCatalogDishes 按菜名幂等补齐 80 道内置家常菜图目录（保留原有 6 道招牌菜及 is_default 语义不变）。
// 仅插入库中尚不存在的同名默认菜，既支持全新部署一次导入，也兼容老数据库平滑升级。
func seedCatalogDishes(db *gorm.DB) error {
	catalog := buildCatalogDishes()

	var existingNames []string
	if err := db.Model(&entity.Dish{}).Where("is_default = ?", true).Pluck("name", &existingNames).Error; err != nil {
		return fmt.Errorf("查询已有默认菜名失败: %w", err)
	}
	nameSet := make(map[string]bool, len(existingNames))
	for _, n := range existingNames {
		nameSet[n] = true
	}

	missing := make([]entity.Dish, 0, len(catalog))
	for _, d := range catalog {
		if !nameSet[d.Name] {
			missing = append(missing, d)
		}
	}
	if len(missing) == 0 {
		return nil // 80 道目录菜已全部就位，跳过写入
	}

	if err := db.CreateInBatches(&missing, 40).Error; err != nil {
		return fmt.Errorf("批量插入目录菜品失败: %w", err)
	}
	log.Printf("[MySQL] 已幂等补齐 %d 道内置家常菜目录（含图片与 V7 配料）\n", len(missing))
	return nil
}
