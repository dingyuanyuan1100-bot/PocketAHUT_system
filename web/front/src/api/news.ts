import { http } from './request'

export interface NewsItem {
  title: string
  content: string
  date: string
  url: string
}

export interface ArticleContent {
  title: string
  content: string
}

export const newsApi = {
  /** 获取新闻列表 */
  getNews: (type?: string) =>
    http.get<NewsItem[]>('/news', type ? { type } : undefined),

  /** 获取文章正文 */
  getArticle: (url: string) =>
    http.get<ArticleContent>('/news/article', { url }),
}
